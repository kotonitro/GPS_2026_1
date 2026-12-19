package inventario

import (
	"sync"
	"testing"

	"backend/internal/pgerrors"
	"backend/internal/testdb"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupInventarioConcurrenciaDB(t *testing.T) *gorm.DB {
	t.Helper()
	return testdb.NuevaBase(t, &Categoria{}, &Producto{})
}

func crearProductoConcurrencia(t *testing.T, db *gorm.DB, stock int) Producto {
	t.Helper()

	categoria := Categoria{NombreCategoria: "Categoria test"}
	require.NoError(t, db.Create(&categoria).Error)

	producto := Producto{
		Nombre:       "Producto test",
		Descripcion:  "Producto para pruebas de concurrencia",
		Precio:       1000,
		Stock:        stock,
		StockMinimo:  1,
		CodigoBarras: "1234567890123",
		Unidad:       "unidades",
		Marca:        "Marca test",
		Estado:       true,
		CategoriaID:  categoria.ID,
	}
	require.NoError(t, db.Create(&producto).Error)
	return producto
}

func TestActualizarProductoConStockAnteriorNoPisaVentaConcurrente(t *testing.T) {
	db := setupInventarioConcurrenciaDB(t)
	producto := crearProductoConcurrencia(t, db, 10)

	stockAnterior := 10
	datosNuevos := Producto{
		Nombre:        producto.Nombre,
		Descripcion:   producto.Descripcion,
		Precio:        producto.Precio,
		Stock:         10,
		StockAnterior: &stockAnterior,
		StockMinimo:   producto.StockMinimo,
		CodigoBarras:  producto.CodigoBarras,
		Unidad:        producto.Unidad,
		Marca:         producto.Marca,
		CategoriaID:   producto.CategoriaID,
	}

	inicio := make(chan struct{})
	var wg sync.WaitGroup
	var errVenta, errActualizacion error

	wg.Add(2)
	go func() {
		defer wg.Done()
		<-inicio
		errVenta = db.Model(&Producto{}).
			Where("id = ?", producto.ID).
			UpdateColumn("stock", gorm.Expr("stock - ?", 2)).Error
	}()
	go func() {
		defer wg.Done()
		<-inicio
		errActualizacion = ActualizarProducto(db, &producto, &datosNuevos)
	}()

	close(inicio)
	wg.Wait()

	require.NoError(t, errVenta)
	require.NoError(t, errActualizacion)

	var actual Producto
	require.NoError(t, db.First(&actual, "id = ?", producto.ID).Error)
	require.Equal(t, 8, actual.Stock, "la edición no debe reponer stock vendido en paralelo")
}

func TestActualizarProductoRechazaAjusteQueDejaStockNegativo(t *testing.T) {
	db := setupInventarioConcurrenciaDB(t)
	producto := crearProductoConcurrencia(t, db, 10)

	// Simula una venta de 2 unidades antes de guardar el formulario.
	require.NoError(t, db.Model(&Producto{}).
		Where("id = ?", producto.ID).
		UpdateColumn("stock", gorm.Expr("stock - ?", 2)).Error)

	stockAnterior := 10
	datosNuevos := Producto{
		Nombre:        producto.Nombre,
		Descripcion:   producto.Descripcion,
		Precio:        producto.Precio,
		Stock:         0,
		StockAnterior: &stockAnterior,
		StockMinimo:   producto.StockMinimo,
		CodigoBarras:  producto.CodigoBarras,
		Unidad:        producto.Unidad,
		Marca:         producto.Marca,
		CategoriaID:   producto.CategoriaID,
	}

	err := ActualizarProducto(db, &producto, &datosNuevos)
	require.ErrorIs(t, err, ErrStockDesactualizado)

	var actual Producto
	require.NoError(t, db.First(&actual, "id = ?", producto.ID).Error)
	require.Equal(t, 8, actual.Stock)
}

func TestProductoStockNoNegativoEnBaseDeDatos(t *testing.T) {
	db := setupInventarioConcurrenciaDB(t)
	producto := crearProductoConcurrencia(t, db, 1)

	err := db.Model(&Producto{}).
		Where("id = ?", producto.ID).
		UpdateColumn("stock", -1).Error
	require.Error(t, err)
	require.True(t, pgerrors.EsViolacionCheck(err), "la base debe rechazar stock negativo con un CHECK")
}
