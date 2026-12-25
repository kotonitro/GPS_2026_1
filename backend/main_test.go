package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestParseAllowedOrigins(t *testing.T) {
	casos := []struct {
		nombre    string
		frontURLs string
		esperado  []string
	}{
		{
			nombre:    "un solo origen",
			frontURLs: "https://pos.ejemplo.cl",
			esperado:  []string{"https://pos.ejemplo.cl"},
		},
		{
			nombre:    "varios orígenes separados por coma",
			frontURLs: "http://localhost:5173, https://pos.ejemplo.cl",
			esperado:  []string{"http://localhost:5173", "https://pos.ejemplo.cl"},
		},
		{
			nombre:    "quita barra final y espacios",
			frontURLs: " http://localhost:5173/ , https://pos.ejemplo.cl/ ",
			esperado:  []string{"http://localhost:5173", "https://pos.ejemplo.cl"},
		},
		{
			nombre:    "ignora entradas vacías",
			frontURLs: "http://localhost:5173, ,",
			esperado:  []string{"http://localhost:5173"},
		},
		{
			nombre:    "vacío usa el origen local por defecto",
			frontURLs: "",
			esperado:  []string{"http://localhost:5173"},
		},
		{
			nombre:    "solo comas usa el origen local por defecto",
			frontURLs: " , / ",
			esperado:  []string{"http://localhost:5173"},
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			obtenido := parseAllowedOrigins(c.frontURLs)
			if !reflect.DeepEqual(obtenido, c.esperado) {
				t.Errorf("parseAllowedOrigins(%q) = %v; esperado %v", c.frontURLs, obtenido, c.esperado)
			}
		})
	}
}

func TestHealthHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/health", healthHandler)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("GET /health = %d; esperado %d", w.Code, http.StatusOK)
	}

	var cuerpo map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &cuerpo); err != nil {
		t.Fatalf("respuesta de /health no es JSON válido: %v", err)
	}
	if cuerpo["status"] != "ok" {
		t.Errorf("status = %q; esperado %q", cuerpo["status"], "ok")
	}
}
