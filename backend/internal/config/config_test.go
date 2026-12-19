package config

import (
	"strings"
	"testing"
)

func baseConfig() AppConfig {
	return AppConfig{
		DBHost:       "localhost",
		DBUser:       "postgres",
		DBPassword:   "secret",
		DBName:       "pos_db",
		DBPort:       "5432",
		JWTSecret:    strings.Repeat("a", minJWTSecretLength),
		CookieDomain: "localhost",
		FrontURL:     "http://localhost:5173",
	}
}

func TestValidate(t *testing.T) {
	casos := []struct {
		nombre      string
		modificar   func(*AppConfig)
		esperaError bool
	}{
		{
			nombre:      "configuración válida",
			modificar:   func(c *AppConfig) {},
			esperaError: false,
		},
		{
			nombre:      "configuración válida con admin inicial",
			modificar:   func(c *AppConfig) { c.InitialAdminUser = "admin"; c.InitialAdminPassword = "ClaveSegura1!" },
			esperaError: false,
		},
		{
			nombre:      "falta DB_HOST",
			modificar:   func(c *AppConfig) { c.DBHost = "" },
			esperaError: true,
		},
		{
			nombre:      "falta JWT_SECRET",
			modificar:   func(c *AppConfig) { c.JWTSecret = "" },
			esperaError: true,
		},
		{
			nombre:      "JWT_SECRET demasiado corto",
			modificar:   func(c *AppConfig) { c.JWTSecret = strings.Repeat("a", minJWTSecretLength-1) },
			esperaError: true,
		},
		{
			nombre:      "JWT_SECRET en el largo mínimo",
			modificar:   func(c *AppConfig) { c.JWTSecret = strings.Repeat("a", minJWTSecretLength) },
			esperaError: false,
		},
		{
			nombre:      "usuario admin sin contraseña",
			modificar:   func(c *AppConfig) { c.InitialAdminUser = "admin" },
			esperaError: true,
		},
		{
			nombre:      "contraseña admin sin usuario",
			modificar:   func(c *AppConfig) { c.InitialAdminPassword = "ClaveSegura1!" },
			esperaError: true,
		},
		{
			nombre:      "contraseña admin demasiado corta",
			modificar:   func(c *AppConfig) { c.InitialAdminUser = "admin"; c.InitialAdminPassword = "corta" },
			esperaError: true,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			cfg := baseConfig()
			caso.modificar(&cfg)

			err := cfg.Validate()

			if caso.esperaError && err == nil {
				t.Errorf("se esperaba un error de validación y no hubo ninguno")
			}
			if !caso.esperaError && err != nil {
				t.Errorf("no se esperaba error y se obtuvo: %v", err)
			}
		})
	}
}
