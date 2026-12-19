package ventas

import (
	"backend/internal/cajas"
	"backend/internal/clientes"
	"backend/internal/inventario"
	"backend/internal/pgerrors"
	"backend/internal/promociones"
	"errors"
	"math"
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func calcularDescuentoItem(cantidad int, precio float64, promo promociones.Promocion) float64 {
	switch promo.Tipo {
	case "NXM":
		if promo.Lleva != nil && promo.Paga != nil {
			lleva := *promo.Lleva
			paga := *promo.Paga
			if lleva > 0 && paga > 0 && lleva > paga {
				sets := cantidad / lleva
				descuentoCant := sets * (lleva - paga)
				return float64(descuentoCant) * precio
			}
		}
	case "porcentaje":
		if promo.Descuento != nil {
			descuento := *promo.Descuento
			if descuento > 0 {
				return float64(cantidad) * precio * (descuento / 100.0)
			}
		}
	case "precio_fijo":
		if promo.Descuento != nil {
			descuento := *promo.Descuento
			if descuento > 0 && precio > descuento {
				unitDiscount := precio - descuento
				return float64(cantidad) * unitDiscount
			}
		}
	}
	return 0
}

type VentasController struct {
	db *gorm.DB
}

func NewVentasController(db *gorm.DB) *VentasController {
	return &VentasController{db: db}
}

type SyncVentasRequest struct {
	Ventas []Venta `json:"ventas" binding:"required"`
}

type SyncResultado struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

var ErrVentaDuplicada = errors.New("La venta ya fue sincronizada")

func (ctrl *VentasController) procesarVentaIndividual(tx *gorm.DB, venta *Venta, empleadoID string, respectOriginalDate bool) error {
	venta.EmpleadoID = empleadoID

	if !respectOriginalDate || venta.FechaEmision.IsZero() {
		venta.FechaEmision = time.Now()
	}

	if len(venta.Detalles) == 0 {
		return errors.New("La venta debe incluir al menos un producto")
	}

	var activePromos []promociones.Promocion
	now := time.Now()
	if err := tx.Where("(fecha_inicio IS NULL OR fecha_inicio <= ?) AND (fecha_fin IS NULL OR fecha_fin >= ?)", now, now).Find(&activePromos).Error; err != nil {
		return err
	}

	// Bloquear los productos en orden estable para evitar deadlocks y validar
	// el stock con la fila ya bloqueada (no con una lectura previa).
	idsSet := make(map[string]struct{}, len(venta.Detalles))
	for _, detalle := range venta.Detalles {
		if detalle.Cantidad <= 0 {
			return errors.New("La cantidad de cada producto debe ser mayor a cero")
		}
		idsSet[detalle.ProductoID] = struct{}{}
	}

	idsProductos := make([]string, 0, len(idsSet))
	for id := range idsSet {
		idsProductos = append(idsProductos, id)
	}
	sort.Strings(idsProductos)

	productos := make(map[string]*inventario.Producto, len(idsProductos))
	for _, id := range idsProductos {
		var producto inventario.Producto
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&producto).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("El producto " + id + " no existe")
			}
			return err
		}
		productos[id] = &producto
	}

	var totalDescuento float64 = 0
	var totalVenta float64 = 0
	cantidadesPorProducto := make(map[string]int, len(idsProductos))

	for i, detalle := range venta.Detalles {
		producto := productos[detalle.ProductoID]

		if producto.Stock < detalle.Cantidad {
			return errors.New("Stock insuficiente para: " + producto.Nombre)
		}

		producto.Stock -= detalle.Cantidad
		cantidadesPorProducto[detalle.ProductoID] += detalle.Cantidad

		var bestDiscount float64 = 0
		for _, promo := range activePromos {
			if promo.ProductoID != nil && *promo.ProductoID == detalle.ProductoID {
				disc := calcularDescuentoItem(detalle.Cantidad, producto.Precio, promo)
				if disc > bestDiscount {
					bestDiscount = disc
				}
			}
		}

		subtotalItem := producto.Precio * float64(detalle.Cantidad)
		montoFinalItem := subtotalItem - bestDiscount
		venta.Detalles[i].MontoFinal = montoFinalItem

		totalDescuento += bestDiscount
		totalVenta += montoFinalItem
	}

	venta.MontoDescuento = totalDescuento
	venta.MontoTotal = totalVenta

	// Descontar solo la columna stock (no reescribir la fila completa del
	// producto, lo que pisaría cambios concurrentes de precio/nombre/stock).
	for _, id := range idsProductos {
		cantidad := cantidadesPorProducto[id]
		resultado := tx.Model(&inventario.Producto{}).
			Where("id = ?", id).
			UpdateColumn("stock", gorm.Expr("stock - ?", cantidad))
		if resultado.Error != nil {
			return resultado.Error
		}
		if resultado.RowsAffected != 1 {
			return errors.New("No se pudo actualizar el stock del producto " + id)
		}
	}

	if err := tx.Create(&venta).Error; err != nil {
		if pgerrors.EsViolacionUnica(err) {
			return ErrVentaDuplicada
		}
		return err
	}

	if venta.MetodoID == cajas.MetodoPagoEfectivoID {
		var turnoActivo cajas.TurnoCaja
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("usuario_id = ? AND estado = ?", empleadoID, cajas.EstadoTurnoAbierto).
			First(&turnoActivo).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("No hay un turno de caja abierto para registrar ventas en efectivo")
			}
			return err
		}

		if err := cajas.ActualizarSaldoEsperado(tx, empleadoID, venta.MontoTotal); err != nil {
			return err
		}
	}

	if venta.MetodoID == "33333333-3333-3333-3333-333333333333" && venta.ClienteID != nil && *venta.ClienteID != "" {
		fiadoFechaInicio := venta.FechaEmision
		if fiadoFechaInicio.IsZero() {
			fiadoFechaInicio = time.Now()
		}

		fiado := Fiado{
			ClienteID:   *venta.ClienteID,
			VentaID:     venta.ID,
			FechaInicio: fiadoFechaInicio,
			FechaLimite: fiadoFechaInicio.AddDate(0, 1, 0),
			MontoTotal:  venta.MontoTotal,
			Pagado:      false,
		}
		if err := tx.Create(&fiado).Error; err != nil {
			return err
		}

		if err := tx.Model(&clientes.Cliente{}).Where("id = ?", *venta.ClienteID).Update("ultima_compra", &fiadoFechaInicio).Error; err != nil {
			return err
		}
	}

	return nil
}

func (ctrl *VentasController) CrearVenta(c *gin.Context) {
	var nuevaVenta Venta

	if err := c.ShouldBindJSON(&nuevaVenta); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error": "Datos inválidos: " + err.Error()})
		return
	}

	// Extraer empleado del contexto
	idEmpleado, existe := c.Get("id_empleado")
	if !existe {
		c.JSON(http.StatusUnauthorized, gin.H{"Error": "No se encontró sesión de empleado"})
		return
	}

	err := ctrl.db.Transaction(func(tx *gorm.DB) error {
		return ctrl.procesarVentaIndividual(tx, &nuevaVenta, idEmpleado.(string), false)
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error": err.Error()})
		return
	}

	// Cargar los datos relacionados
	ctrl.db.Preload("MetodoPago").Preload("Detalles").Preload("Detalles.Producto").Preload("Fiado").Preload("Caja").Preload("Empleado").First(&nuevaVenta, "id = ?", nuevaVenta.ID)

	c.JSON(http.StatusCreated, gin.H{
		"mensaje": "Venta creada",
		"venta":   nuevaVenta,
	})
}

// SyncVentasOffline recibe un lote de ventas creadas offline, valida duplicados por UUID
// y las procesa respetando las fechas originales enviadas por el cliente.
func (ctrl *VentasController) SyncVentasOffline(c *gin.Context) {
	var req SyncVentasRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error": "Datos inválidos: " + err.Error()})
		return
	}

	idEmpleado, existe := c.Get("id_empleado")
	if !existe {
		c.JSON(http.StatusUnauthorized, gin.H{"Error": "No se encontró sesión de empleado"})
		return
	}

	var resultados []SyncResultado

	for _, venta := range req.Ventas {
		if venta.ID == "" {
			resultados = append(resultados, SyncResultado{ID: "", Status: "error", Error: "El UUID de la venta es requerido"})
			continue
		}

		// Validar duplicado por UUID
		var existing Venta
		if err := ctrl.db.First(&existing, "id = ?", venta.ID).Error; err == nil {
			resultados = append(resultados, SyncResultado{ID: venta.ID, Status: "duplicado", Error: "La venta ya fue sincronizada"})
			continue
		}

		err := ctrl.db.Transaction(func(tx *gorm.DB) error {
			return ctrl.procesarVentaIndividual(tx, &venta, idEmpleado.(string), true)
		})

		if err != nil {
			if errors.Is(err, ErrVentaDuplicada) {
				resultados = append(resultados, SyncResultado{ID: venta.ID, Status: "duplicado", Error: ErrVentaDuplicada.Error()})
			} else {
				resultados = append(resultados, SyncResultado{ID: venta.ID, Status: "error", Error: err.Error()})
			}
		} else {
			resultados = append(resultados, SyncResultado{ID: venta.ID, Status: "ok"})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"mensaje":    "Sincronización completada",
		"resultados": resultados,
	})
}

func (ctrl *VentasController) GetVentas(c *gin.Context) {
	ventas, err := ObtenerTodasVentas(ctrl.db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"Error": "Error al obtener las ventas"})
		return
	}

	c.JSON(http.StatusOK, ventas)
}

func (ctrl *VentasController) GetVentaByID(c *gin.Context) {
	id := c.Param("id")

	venta, err := ObtenerVentaPorID(ctrl.db, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"Error": "Venta no encontrada"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"Error": "Error al buscar la venta"})
		return
	}

	c.JSON(http.StatusOK, venta)
}

func (ctrl *VentasController) UpdateVenta(c *gin.Context) {
	id := c.Param("id")

	ventaExistente, err := ObtenerVentaPorID(ctrl.db, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"Error": "La venta que intenta actualizar no existe"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"Error": "Error al buscar la venta"})
		return
	}

	var datosNuevos Venta
	if err := c.ShouldBindJSON(&datosNuevos); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error": "Datos inválidos"})
		return
	}

	if err := ActualizarVenta(ctrl.db, ventaExistente, &datosNuevos); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"Error": "No se pudo actualizar la venta"})
		return
	}

	ventaActualizada, _ := ObtenerVentaPorID(ctrl.db, id)

	c.JSON(http.StatusOK, gin.H{
		"mensaje": "Venta actualizada exitosamente",
		"venta":   ventaActualizada,
	})
}

func (ctrl *VentasController) DeleteVenta(c *gin.Context) {
	id := c.Param("id")

	if err := EliminarVenta(ctrl.db, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"Error": "No se pudo eliminar la venta"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensaje": "Venta eliminada exitosamente"})
}

type AbonoRequest struct {
	Monto float64 `json:"monto"`
}

func (ctrl *VentasController) RegistrarAbono(c *gin.Context) {
	clienteID := c.Param("id")
	var req AbonoRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error": "Datos inválidos: " + err.Error()})
		return
	}

	if req.Monto <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"Error": "El monto del abono debe ser mayor a cero"})
		return
	}

	err := ctrl.db.Transaction(func(tx *gorm.DB) error {
		// 1. Obtener cliente
		var cliente clientes.Cliente
		if err := tx.First(&cliente, "id = ?", clienteID).Error; err != nil {
			return errors.New("Cliente no encontrado")
		}

		if cliente.FiadoActual <= 0 {
			return errors.New("El cliente no registra deuda pendiente")
		}

		// Asegurar que no abone más de lo que debe
		if req.Monto > cliente.FiadoActual {
			return errors.New("El abono no puede ser mayor que la deuda total del cliente")
		}

		// 2. Descontar del saldo acumulado del cliente
		cliente.FiadoActual = math.Max(cliente.FiadoActual-req.Monto, 0)
		if err := tx.Save(&cliente).Error; err != nil {
			return err
		}

		// 3. Buscar fiados pendientes ordenados por antigüedad
		var fiadosPendientes []Fiado
		if err := tx.Where("cliente_id = ? AND pagado = false", cliente.ID).Order("fecha_inicio ASC").Find(&fiadosPendientes).Error; err != nil {
			return err
		}

		montoRestante := req.Monto
		for i := range fiadosPendientes {
			if montoRestante >= fiadosPendientes[i].MontoTotal {
				fiadosPendientes[i].Pagado = true
				montoRestante -= fiadosPendientes[i].MontoTotal
				if err := tx.Save(&fiadosPendientes[i]).Error; err != nil {
					return err
				}
			} else {
				// Si el abono no cubre por completo esta deuda (o es el remanente),
				// marcamos todos los fiados que quedan activos para renovarles el plazo de 30 días
				for j := i; j < len(fiadosPendientes); j++ {
					fiadosPendientes[j].FechaInicio = time.Now()
					fiadosPendientes[j].FechaLimite = time.Now().AddDate(0, 1, 0) // Nuevos 30 días
					if err := tx.Save(&fiadosPendientes[j]).Error; err != nil {
						return err
					}
				}
				break
			}
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensaje": "Abono registrado con éxito"})
}
