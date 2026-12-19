package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const minJWTSecretLength = 32
const minInitialAdminPasswordLength = 8

type AppConfig struct {
	DBHost               string
	DBUser               string
	DBPassword           string
	DBName               string
	DBPort               string
	JWTSecret            string
	CookieDomain         string
	CookieSecure         bool
	FrontURL             string
	InitialAdminUser     string
	InitialAdminPassword string
}

func LoadConfig() *AppConfig {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Aviso: No se encontro el archivo .env")
	}

	config := &AppConfig{
		DBHost:               os.Getenv("DB_HOST"),
		DBUser:               os.Getenv("DB_USER"),
		DBPassword:           os.Getenv("DB_PASSWORD"),
		DBName:               os.Getenv("DB_NAME"),
		DBPort:               os.Getenv("DB_PORT"),
		JWTSecret:            os.Getenv("JWT_SECRET"),
		CookieDomain:         os.Getenv("COOKIE_DOMAIN"),
		CookieSecure:         parseBoolEnv("COOKIE_SECURE"),
		FrontURL:             os.Getenv("FRONT_URL"),
		InitialAdminUser:     strings.TrimSpace(os.Getenv("INITIAL_ADMIN_USER")),
		InitialAdminPassword: os.Getenv("INITIAL_ADMIN_PASSWORD"),
	}

	if config.FrontURL == "" {
		config.FrontURL = "http://localhost:5173"
	}

	if config.CookieDomain == "" {
		config.CookieDomain = "localhost"
	}

	if err := config.Validate(); err != nil {
		log.Fatal("Error de configuración: ", err)
	}

	return config
}

func parseBoolEnv(name string) bool {
	valor := strings.TrimSpace(os.Getenv(name))
	if valor == "" {
		return false
	}
	activo, err := strconv.ParseBool(valor)
	if err != nil {
		log.Fatalf("Error de configuración: %s debe ser true o false (valor recibido: %q)", name, valor)
	}
	return activo
}

func (c *AppConfig) Validate() error {
	if c.DBHost == "" || c.DBUser == "" || c.DBPassword == "" || c.DBName == "" || c.DBPort == "" {
		return errors.New("faltan variables de entorno para la base de datos")
	}

	if c.JWTSecret == "" {
		return errors.New("JWT_SECRET no está configurado")
	}

	if len(c.JWTSecret) < minJWTSecretLength {
		return fmt.Errorf("JWT_SECRET debe tener al menos %d caracteres", minJWTSecretLength)
	}

	if (c.InitialAdminUser == "") != (c.InitialAdminPassword == "") {
		return errors.New("INITIAL_ADMIN_USER e INITIAL_ADMIN_PASSWORD deben definirse juntos")
	}

	if c.InitialAdminPassword != "" && len(c.InitialAdminPassword) < minInitialAdminPasswordLength {
		return fmt.Errorf("INITIAL_ADMIN_PASSWORD debe tener al menos %d caracteres", minInitialAdminPasswordLength)
	}

	return nil
}
