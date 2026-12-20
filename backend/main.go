package main

import (
	"net/http"
	"strings"

	"backend/internal/auth"
	"backend/internal/cajas"
	"backend/internal/clientes"
	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/empleados"
	"backend/internal/inventario"
	"backend/internal/promociones"
	"backend/internal/validations"
	"backend/internal/ventas"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

func parseAllowedOrigins(frontURLs string) []string {
	origins := make([]string, 0)
	for _, origin := range strings.Split(frontURLs, ",") {
		origin = strings.TrimSpace(origin)
		if origin == "" {
			continue
		}
		origin = strings.TrimRight(origin, "/")
		if origin == "" {
			continue
		}
		origins = append(origins, origin)
	}
	if len(origins) == 0 {
		return []string{"http://localhost:5173"}
	}
	return origins
}

// healthHandler responde el healthcheck de Docker y del proxy, sin exigir sesión.
func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func main() {

	cfg := config.LoadConfig()

	db := database.Connect(cfg)
	database.Migrations(db)

	config.InitialSetup(db, cfg)

	validations.ValidationsConfig()

	r := gin.Default()

	// Healthcheck para Docker y el proxy (Nginx/Caddy); no requiere sesión.
	r.GET("/health", healthHandler)

	corsCfg := cors.DefaultConfig()
	// Orígenes permitidos desde FRONT_URL (admite varios separados por coma).
	corsCfg.AllowOrigins = parseAllowedOrigins(cfg.FrontURL)
	// Permitir envío de credenciales (cookie de sesión).
	corsCfg.AllowCredentials = true
	// Métodos permitidos.
	corsCfg.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	// Headers permitidos.
	corsCfg.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}

	r.Use(cors.New(corsCfg))
	api := r.Group("/api")

	authCtrl := auth.NewAuthController(db, cfg.JWTSecret, cfg.CookieDomain, cfg.CookieSecure)
	authMiddleware := authCtrl.AuthMiddleware()

	auth.RoutesConfig(api, authCtrl, authMiddleware)
	cajas.RoutesConfig(api, db, authMiddleware)
	clientes.RoutesConfig(api, db, authMiddleware)
	empleados.RoutesConfig(api, db, authMiddleware)
	inventario.RoutesConfig(api, db, authMiddleware)
	ventas.ConfigurarRutas(api, db, authMiddleware)
	promociones.RoutesConfig(api, db, authMiddleware)

	r.Run(":8080")
}
