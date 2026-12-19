package cajas

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"

	"backend/internal/empleados"
	"backend/internal/testdb"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupTurnosDB(t *testing.T) (*gorm.DB, empleados.Empleado, Caja) {
	t.Helper()

	db := testdb.NuevaBase(t,
		&empleados.Rol{}, &empleados.Empleado{},
		&Caja{}, &TurnoCaja{},
	)
	require.NoError(t, db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_turno_caja_usuario_abierto ON turno_cajas (usuario_id) WHERE estado = 'abierto'`).Error)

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

	caja := Caja{Nombre: "Caja Test", Ubicacion: "Local Test", Activo: true}
	require.NoError(t, db.Create(&caja).Error)

	return db, empleado, caja
}

func TestAbrirTurnoConcurrenteSoloCreaUno(t *testing.T) {
	db, empleado, caja := setupTurnosDB(t)
	ctrl := NewTurnoController(db)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/turnos/apertura", func(c *gin.Context) {
		c.Set("id_empleado", empleado.ID)
		c.Next()
	}, ctrl.AbrirTurno)

	cuerpo := []byte(fmt.Sprintf(`{"id_caja":%q,"saldo_inicial":1000}`, caja.ID))

	inicio := make(chan struct{})
	respuestas := make([]*httptest.ResponseRecorder, 2)
	var wg sync.WaitGroup

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			req := httptest.NewRequest(http.MethodPost, "/turnos/apertura", bytes.NewReader(cuerpo))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			<-inicio
			router.ServeHTTP(rec, req)
			respuestas[i] = rec
		}(i)
	}

	close(inicio)
	wg.Wait()

	codigos := make([]int, 0, len(respuestas))
	for _, rec := range respuestas {
		codigos = append(codigos, rec.Code)
	}
	sort.Ints(codigos)
	require.Equal(t, []int{http.StatusCreated, http.StatusConflict}, codigos)

	var abiertos int64
	require.NoError(t, db.Model(&TurnoCaja{}).
		Where("usuario_id = ? AND estado = ?", empleado.ID, EstadoTurnoAbierto).
		Count(&abiertos).Error)
	require.EqualValues(t, 1, abiertos)
}

func TestCerrarTurnoConcurrenteSoloCierraUnaVez(t *testing.T) {
	db, empleado, caja := setupTurnosDB(t)

	turno := TurnoCaja{
		UsuarioID:     empleado.ID,
		CajaID:        caja.ID,
		SaldoInicial:  1000,
		SaldoEsperado: 1500,
		Estado:        EstadoTurnoAbierto,
	}
	require.NoError(t, CrearTurno(db, &turno))

	inicio := make(chan struct{})
	errores := make([]error, 2)
	var wg sync.WaitGroup

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-inicio
			_, errores[i] = CerrarTurno(db, turno.ID, 1400)
		}(i)
	}

	close(inicio)
	wg.Wait()

	exitos := 0
	cerrados := 0
	for _, err := range errores {
		if err == nil {
			exitos++
		} else if err.Error() == "El turno ya se encuentra cerrado" {
			cerrados++
		} else {
			t.Fatalf("error inesperado al cerrar turno: %v", err)
		}
	}
	require.Equal(t, 1, exitos)
	require.Equal(t, 1, cerrados)

	var actual TurnoCaja
	require.NoError(t, db.First(&actual, "id = ?", turno.ID).Error)
	require.Equal(t, EstadoTurnoCerrado, actual.Estado)
	require.Equal(t, 1400.0, actual.SaldoReal)
	require.Equal(t, -100.0, actual.Diferencia)
}
