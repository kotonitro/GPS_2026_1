package ventas

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"

	"backend/internal/cajas"
	"backend/internal/clientes"
	"backend/internal/empleados"
	"backend/internal/inventario"
	"backend/internal/promociones"
	"backend/internal/testdb"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupVentasDB(t *testing.T) (*gorm.DB, *VentasController, empleados.Empleado, cajas.Caja, MetodoPago) {
	t.Helper()

	db := testdb.NuevaBase(t,
		&empleados.Rol{}, &empleados.Empleado{},
		&clientes.Cliente{},
		&cajas.Caja{}, &cajas.TurnoCaja{},
		&inventario.Categoria{}, &inventario.Producto{},
		&promociones.Promocion{},
		&MetodoPago{}, &Venta{}, &DetalleVenta{}, &Fiado{},
	)

	rol := empleados.Rol{Nombre: "Empleado Test", Descripcion: "test", EsAdmin: false}
	require.NoError(t, db.Create(&rol).Error)

	empleado := empleados.Empleado{
		Rut:        "11111111-1",
		Nombre:     "Cajero Test",
		Usuario:    "cajero_test",
		Contrasena: "hash",
		Telefono:   "999999999",
		Activo:     true,
		RolID:      rol.ID,
	}
	require.NoError(t, db.Create(&empleado).Error)

	caja := cajas.Caja{Nombre: "Caja Test", Ubicacion: "Local Test", Activo: true}
	require.NoError(t, db.Create(&caja).Error)

	metodo := MetodoPago{ID: "22222222-2222-2222-2222-222222222222", NombreMetodo: "Tarjeta"}
	require.NoError(t, db.Create(&metodo).Error)

	return db, NewVentasController(db), empleado, caja, metodo
}

func crearProductoTest(t *testing.T, db *gorm.DB, nombre string, stock int, precio float64) inventario.Producto {
	t.Helper()

	categoria := inventario.Categoria{NombreCategoria: "Categoria " + nombre}
	require.NoError(t, db.Create(&categoria).Error)

	producto := inventario.Producto{
		Nombre:       nombre,
		Precio:       precio,
		Stock:        stock,
		StockMinimo:  0,
		CodigoBarras: "1234567890123",
		Estado:       true,
		CategoriaID:  categoria.ID,
	}
	require.NoError(t, db.Create(&producto).Error)
	return producto
}

func TestVentasConcurrentesNoSobrevendenStock(t *testing.T) {
	db, ctrl, empleado, caja, metodo := setupVentasDB(t)
	producto := crearProductoTest(t, db, "Ultimo stock", 5, 1000)

	const intentos = 10
	inicio := make(chan struct{})
	errores := make([]error, intentos)
	var wg sync.WaitGroup

	for i := 0; i < intentos; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			venta := Venta{
				CajaID:   caja.ID,
				MetodoID: metodo.ID,
				Detalles: []DetalleVenta{{ProductoID: producto.ID, Cantidad: 1}},
			}

			<-inicio
			errores[i] = db.Transaction(func(tx *gorm.DB) error {
				return ctrl.procesarVentaIndividual(tx, &venta, empleado.ID, false)
			})
		}(i)
	}

	close(inicio)
	wg.Wait()

	exitos := 0
	sinStock := 0
	for _, err := range errores {
		switch {
		case err == nil:
			exitos++
		case strings.Contains(err.Error(), "Stock insuficiente"):
			sinStock++
		default:
			t.Fatalf("error inesperado en venta concurrente: %v", err)
		}
	}

	require.Equal(t, 5, exitos, "solo deben venderse las 5 unidades disponibles")
	require.Equal(t, intentos-5, sinStock)

	var actual inventario.Producto
	require.NoError(t, db.First(&actual, "id = ?", producto.ID).Error)
	require.Equal(t, 0, actual.Stock, "el stock no puede quedar negativo")

	var unidadesVendidas int64
	require.NoError(t, db.Model(&DetalleVenta{}).
		Where("producto_id = ?", producto.ID).
		Select("COALESCE(SUM(cantidad), 0)").
		Scan(&unidadesVendidas).Error)
	require.EqualValues(t, 5, unidadesVendidas)
}

func TestVentasConcurrentesConProductosEnOrdenInversoNoBloquean(t *testing.T) {
	db, ctrl, empleado, caja, metodo := setupVentasDB(t)
	productoA := crearProductoTest(t, db, "Producto A", 10, 500)
	productoB := crearProductoTest(t, db, "Producto B", 10, 700)

	const intentos = 10
	inicio := make(chan struct{})
	errores := make([]error, intentos)
	var wg sync.WaitGroup

	for i := 0; i < intentos; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			ids := []string{productoA.ID, productoB.ID}
			if i%2 == 1 {
				ids = []string{productoB.ID, productoA.ID}
			}

			venta := Venta{
				CajaID:   caja.ID,
				MetodoID: metodo.ID,
				Detalles: []DetalleVenta{
					{ProductoID: ids[0], Cantidad: 1},
					{ProductoID: ids[1], Cantidad: 1},
				},
			}

			<-inicio
			errores[i] = db.Transaction(func(tx *gorm.DB) error {
				return ctrl.procesarVentaIndividual(tx, &venta, empleado.ID, false)
			})
		}(i)
	}

	close(inicio)
	wg.Wait()

	for i, err := range errores {
		require.NoError(t, err, "venta %d falló (posible deadlock por orden de bloqueo)", i)
	}

	for _, producto := range []inventario.Producto{productoA, productoB} {
		var actual inventario.Producto
		require.NoError(t, db.First(&actual, "id = ?", producto.ID).Error)
		require.Equal(t, 0, actual.Stock)
	}
}

func TestSyncOfflineConcurrenteMismoUUIDNoDuplicaVenta(t *testing.T) {
	db, ctrl, empleado, caja, metodo := setupVentasDB(t)
	producto := crearProductoTest(t, db, "Producto sync", 5, 1000)

	venta := Venta{
		ID:       "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		CajaID:   caja.ID,
		MetodoID: metodo.ID,
		Detalles: []DetalleVenta{{ProductoID: producto.ID, Cantidad: 1}},
	}
	cuerpo, err := json.Marshal(SyncVentasRequest{Ventas: []Venta{venta}})
	require.NoError(t, err)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/sync", func(c *gin.Context) {
		c.Set("id_empleado", empleado.ID)
		c.Next()
	}, ctrl.SyncVentasOffline)

	inicio := make(chan struct{})
	respuestas := make([]*httptest.ResponseRecorder, 2)
	var wg sync.WaitGroup

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			req := httptest.NewRequest(http.MethodPost, "/sync", bytes.NewReader(cuerpo))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			<-inicio
			router.ServeHTTP(rec, req)
			respuestas[i] = rec
		}(i)
	}

	close(inicio)
	wg.Wait()

	estados := make([]string, 0, len(respuestas))
	for _, rec := range respuestas {
		require.Equal(t, http.StatusOK, rec.Code)

		var respuesta struct {
			Resultados []SyncResultado `json:"resultados"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &respuesta))
		require.Len(t, respuesta.Resultados, 1)
		estados = append(estados, respuesta.Resultados[0].Status)
	}

	sort.Strings(estados)
	require.Equal(t, []string{"duplicado", "ok"}, estados)

	var ventas int64
	require.NoError(t, db.Model(&Venta{}).Where("id = ?", venta.ID).Count(&ventas).Error)
	require.EqualValues(t, 1, ventas)

	var actual inventario.Producto
	require.NoError(t, db.First(&actual, "id = ?", producto.ID).Error)
	require.Equal(t, 4, actual.Stock, "la venta duplicada no debe descontar stock dos veces")
}
