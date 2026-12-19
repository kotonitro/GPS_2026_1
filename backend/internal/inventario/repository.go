package inventario

import (
	"backend/internal/pgerrors"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ErrStockDesactualizado se devuelve cuando un ajuste de stock basado en la
// vista del formulario dejaría el stock en negativo (hubo ventas concurrentes).
var ErrStockDesactualizado = errors.New("El stock cambió mientras editabas el producto; recarga los datos e inténtalo de nuevo")

// ---- PRODUCTOS ----
// Recibe la BD y un puntero al producto para inyectarle el UUID
func GuardarProducto(db *gorm.DB, producto *Producto) error {
	err := db.Create(producto).Error
	return err
}

// ver todos los productos ACTIVOS de la base de datos.
func ObtenerTodosProductos(db *gorm.DB) ([]Producto, error) {
	var productos []Producto
	// Ocultamos los productos descontinuados
	if err := db.Preload("Categoria").Where("estado = ?", true).Find(&productos).Error; err != nil {
		return nil, err
	}
	return productos, nil
}

// ObtenerProductoPorID busca un producto por su ID, incluyendo su categoría.
func ObtenerProductoPorID(db *gorm.DB, id string) (*Producto, error) {
	var producto Producto
	if err := db.Preload("Categoria").First(&producto, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &producto, nil
}

func ObtenerProductoPorCodigo(db *gorm.DB, codigo string) (*Producto, error) {
	var producto Producto
	// Usamos Preload para que también nos traiga los datos de su categoría
	if err := db.Preload("Categoria").First(&producto, "codigo_barras = ?", codigo).Error; err != nil {
		return nil, err
	}
	return &producto, nil
}

// ActualizarProducto actualiza los datos de un producto en la base de datos.
// Si datosNuevos.StockAnterior viene informado, el stock se ajusta como delta
// sobre el valor actual bloqueado en la transacción, de modo que una venta
// concurrente no se pierde. Si no viene, se mantiene el comportamiento de
// fijar el stock al valor recibido.
func ActualizarProducto(db *gorm.DB, productoExistente *Producto, datosNuevos *Producto) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var actual Producto
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&actual, "id = ?", productoExistente.ID).Error; err != nil {
			return err
		}

		nuevoStock := datosNuevos.Stock
		if datosNuevos.StockAnterior != nil {
			delta := datosNuevos.Stock - *datosNuevos.StockAnterior
			nuevoStock = actual.Stock + delta
			if nuevoStock < 0 {
				return ErrStockDesactualizado
			}
		}

		if err := tx.Model(&Producto{}).Where("id = ?", actual.ID).Updates(map[string]interface{}{
			"nombre":        datosNuevos.Nombre,
			"descripcion":   datosNuevos.Descripcion,
			"stock":         nuevoStock,
			"stock_minimo":  datosNuevos.StockMinimo,
			"precio":        datosNuevos.Precio,
			"unidad":        datosNuevos.Unidad,
			"marca":         datosNuevos.Marca,
			"codigo_barras": datosNuevos.CodigoBarras,
			"categoria_id":  datosNuevos.CategoriaID,
		}).Error; err != nil {
			if pgerrors.EsViolacionCheck(err) {
				return ErrStockDesactualizado
			}
			return err
		}

		return nil
	})
}

// Desactivamos un producto en la base de datos, marcándolo como descontinuado
func EliminarProducto(db *gorm.DB, id string) error {
	var count int64
	if err := db.Table("detalle_ventas").Where("producto_id = ?", id).Count(&count).Error; err != nil {
		// En caso de que la tabla se llame detalle_venta (singular) probamos ambas
		if err2 := db.Table("detalle_venta").Where("producto_id = ?", id).Count(&count).Error; err2 != nil {
			return err2
		}
	}
	if count > 0 {
		return errors.New("no se puede eliminar el producto porque ya tiene ventas asociadas")
	}
	return db.Model(&Producto{}).Where("id = ?", id).Update("estado", false).Error
}

// ---- CATEGORIAS ----

func GuardarCategoria(db *gorm.DB, categoria *Categoria) error {
	return db.Create(categoria).Error
}

// Obtener todas las categorías de la base de datos.
func ObtenerTodasCategorias(db *gorm.DB) ([]Categoria, error) {
	var categorias []Categoria
	if err := db.Find(&categorias).Error; err != nil {
		return nil, err
	}
	return categorias, nil
}

// modifica el nombre de una categoría existente
func ActualizarCategoria(db *gorm.DB, id string, datosNuevos *Categoria) error {
	return db.Model(&Categoria{}).Where("id = ?", id).Updates(datosNuevos).Error
}

// borra una categoría de la base de datos
func EliminarCategoria(db *gorm.DB, id string) error {
	// 1. Verificar si hay productos activos usando esta categoría
	var count int64
	db.Model(&Producto{}).Where("categoria_id = ? AND estado = ?", id, true).Count(&count)
	if count > 0 {
		return errors.New("hay productos activos")
	}

	// 2. Eliminar físicamente los productos descontinuados (estado = false)
	db.Unscoped().Where("categoria_id = ? AND estado = ?", id, false).Delete(&Producto{})

	// 3. Eliminar la categoría
	return db.Where("id = ?", id).Delete(&Categoria{}).Error
}
