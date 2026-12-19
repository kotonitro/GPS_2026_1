package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAdminMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	casos := []struct {
		nombre         string
		esAdmin        any
		tieneContexto  bool
		esperadoStatus int
	}{
		{
			nombre:         "admin permitido",
			esAdmin:        true,
			tieneContexto:  true,
			esperadoStatus: http.StatusOK,
		},
		{
			nombre:         "empleado sin privilegios rechazado",
			esAdmin:        false,
			tieneContexto:  true,
			esperadoStatus: http.StatusForbidden,
		},
		{
			nombre:         "sin contexto de autenticación",
			tieneContexto:  false,
			esperadoStatus: http.StatusUnauthorized,
		},
		{
			nombre:         "valor no booleano rechazado",
			esAdmin:        "true",
			tieneContexto:  true,
			esperadoStatus: http.StatusForbidden,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			router := gin.New()
			llegoAlSiguiente := false

			router.GET("/prueba",
				func(c *gin.Context) {
					if caso.tieneContexto {
						c.Set("es_admin", caso.esAdmin)
					}
				},
				AdminMiddleware(),
				func(c *gin.Context) {
					llegoAlSiguiente = true
					c.Status(http.StatusOK)
				},
			)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/prueba", nil)
			router.ServeHTTP(w, req)

			if w.Code != caso.esperadoStatus {
				t.Errorf("status = %d; esperado %d (body: %s)", w.Code, caso.esperadoStatus, w.Body.String())
			}

			esperaLlegar := caso.esperadoStatus == http.StatusOK
			if llegoAlSiguiente != esperaLlegar {
				t.Errorf("llegó al siguiente handler = %v; esperado %v", llegoAlSiguiente, esperaLlegar)
			}
		})
	}
}
