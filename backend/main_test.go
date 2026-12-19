package main

import (
	"reflect"
	"testing"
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
