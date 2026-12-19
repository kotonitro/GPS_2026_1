package testdb

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const dsnPorDefecto = "host=localhost user=postgres password=admin123 dbname=pos_db port=5432 sslmode=disable"

// NuevaBase crea un schema temporal aislado en la base de datos de pruebas y
// devuelve una conexión GORM apuntando a él. El schema se elimina al terminar
// el test, por lo que varios paquetes pueden correr tests en paralelo sin
// pisarse.
//
// La conexión se toma de TEST_DATABASE_DSN si está definida; si no, se usa la
// misma base que el CI (postgres/admin123/pos_db en localhost:5432).
func NuevaBase(t *testing.T, modelos ...interface{}) *gorm.DB {
	t.Helper()

	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if dsn == "" {
		dsn = dsnPorDefecto
	}

	admin, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("no se pudo conectar a la base de datos de pruebas: %v", err)
	}

	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())
	if err := admin.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatalf("no se pudo crear el schema de pruebas: %v", err)
	}

	db, err := gorm.Open(postgres.Open(conSearchPath(dsn, schema)), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("no se pudo abrir el schema de pruebas: %v", err)
	}

	if len(modelos) > 0 {
		if err := db.AutoMigrate(modelos...); err != nil {
			t.Fatalf("no se pudieron migrar las tablas de prueba: %v", err)
		}
	}

	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		if err := admin.Exec("DROP SCHEMA IF EXISTS " + schema + " CASCADE").Error; err != nil {
			t.Logf("no se pudo eliminar el schema %s: %v", schema, err)
		}
		if sqlDB, err := admin.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	return db
}

func conSearchPath(dsn, schema string) string {
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		separador := "?"
		if strings.Contains(dsn, "?") {
			separador = "&"
		}
		return dsn + separador + "search_path=" + schema
	}
	return dsn + " search_path=" + schema
}
