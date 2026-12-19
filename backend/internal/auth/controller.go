package auth

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type EmpleadoAuth struct {
	ID         string
	Nombre     string
	Usuario    string
	Contrasena string
	Rol        string
	EsAdmin    bool
	Activo     bool
}

func (EmpleadoAuth) TableName() string {
	return "empleados"
}

type AuthController struct {
	db        *gorm.DB
	jwtSecret string
	domain    string
	secure    bool
}

func NewAuthController(db *gorm.DB, secret string, domain string, secure bool) *AuthController {
	return &AuthController{
		db:        db,
		jwtSecret: secret,
		domain:    domain,
		secure:    secure,
	}
}

type LoginInput struct {
	Usuario    string `json:"usuario" binding:"required"`
	Contrasena string `json:"contrasena" binding:"required"`
}

type JWTClaims struct {
	ID string `json:"id_empleado"`
	jwt.RegisteredClaims
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var input LoginInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Debe enviar usuario y contraseña."})
		return
	}

	var empleado EmpleadoAuth

	err := ctrl.db.Table("empleados").
		Select("empleados.id, empleados.nombre, empleados.usuario, empleados.contrasena, empleados.activo, roles.nombre as rol, roles.es_admin").
		Joins("JOIN roles ON empleados.rol_id = roles.id").
		Where("empleados.usuario = ?", input.Usuario).
		First(&empleado).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales inválidas."})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor."})
		return
	}

	if !empleado.Activo {
		c.JSON(http.StatusForbidden, gin.H{"error": "Esta cuenta de empleado esta desactivada."})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(empleado.Contrasena), []byte(input.Contrasena))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales inválidas."})
		return
	}

	tiempoExpiracion := time.Now().Add(24 * time.Hour)
	claims := JWTClaims{
		ID: empleado.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(tiempoExpiracion),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(ctrl.jwtSecret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno al generar el token de autorización."})
		return
	}

	c.SetCookie(
		"auth",
		tokenString,
		int(24*time.Hour.Seconds()),
		"/",
		ctrl.domain,
		ctrl.secure,
		true,
	)

	c.JSON(http.StatusOK, gin.H{
		"mensaje": "Sesión iniciada exitosamente.",
		"empleado": gin.H{
			"id_empleado": empleado.ID,
			"usuario":     empleado.Usuario,
			"nombre":      empleado.Nombre,
			"rol":         empleado.Rol,
			"es_admin":    empleado.EsAdmin,
		},
	})
}

func (ctrl *AuthController) Logout(c *gin.Context) {
	c.SetCookie(
		"auth",
		"",
		-1,
		"/",
		ctrl.domain,
		ctrl.secure,
		true,
	)

	c.JSON(http.StatusOK, gin.H{
		"mensaje": "Sesión cerrada exitosamente.",
	})
}

type EmpleadoResponse struct {
	ID      string `json:"id_empleado"`
	Usuario string `json:"usuario"`
	Nombre  string `json:"nombre"`
	Rol     string `json:"rol"`
	EsAdmin bool   `json:"es_admin"`
}

func (ctrl *AuthController) Me(c *gin.Context) {
	ID, exists := c.Get("id_empleado")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesión no encontrada."})
		return
	}

	var sesion EmpleadoResponse

	err := ctrl.db.Table("empleados").
		Select("empleados.id, empleados.usuario, empleados.nombre, roles.nombre as rol, roles.es_admin").
		Joins("JOIN roles ON empleados.rol_id = roles.id").
		Where("empleados.id = ?", ID).
		First(&sesion).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "El empleado ya no existe en el sistema."})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno al obtener los datos del empleado."})
		return
	}

	c.JSON(http.StatusOK, sesion)
}
