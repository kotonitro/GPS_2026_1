package database

import (
	"backend/internal/cajas"
	"backend/internal/clientes"
	"backend/internal/config"
	"backend/internal/empleados"
	"backend/internal/inventario"
	"backend/internal/promociones"
	"backend/internal/ventas"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Inicializa la conexión a PostgreSQL
func Connect(cfg *config.AppConfig) *gorm.DB {

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Error: No se pudo conectar a la base de datos \n", err)
	}

	fmt.Println("Conexión con la base de datos establecida")

	return db
}

// Migra automaticamente las tablas
func Migrations(db *gorm.DB) {
	err := db.AutoMigrate(
		&empleados.Empleado{},
		&empleados.Rol{},
		&clientes.Cliente{},
		&cajas.Caja{},
		&cajas.TurnoCaja{},
		&inventario.Categoria{},
		&inventario.Producto{},
		&promociones.Promocion{},
		&promociones.DetallePromocion{},
		&ventas.MetodoPago{},
		&ventas.Venta{},
		&ventas.DetalleVenta{},
		&ventas.Fiado{},
	)

	if err != nil {
		log.Fatal("Error fatal al ejecutar las migraciones: ", err)
	}

	crearIndiceTurnoAbiertoUnico(db)

	log.Println("Migraciones ejecutadas exitosamente")
}

// crearIndiceTurnoAbiertoUnico agrega la restricción de un solo turno abierto
// por usuario. Si ya existen duplicados (por la carrera antigua), no se crea
// el índice para no impedir el arranque; se avisa para resolverlos a mano.
func crearIndiceTurnoAbiertoUnico(db *gorm.DB) {
	var duplicados int64
	err := db.Raw(`
		SELECT COUNT(*) FROM (
			SELECT usuario_id
			FROM turno_cajas
			WHERE estado = 'abierto'
			GROUP BY usuario_id
			HAVING COUNT(*) > 1
		) AS turnos_duplicados`).Scan(&duplicados).Error
	if err != nil {
		log.Println("Advertencia: no se pudo comprobar turnos abiertos duplicados:", err)
		return
	}
	if duplicados > 0 {
		log.Printf("Advertencia: %d usuario(s) tienen más de un turno abierto; no se crea el índice único. Ciérralos y reinicia.", duplicados)
		return
	}

	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_turno_caja_usuario_abierto ON turno_cajas (usuario_id) WHERE estado = 'abierto'`).Error; err != nil {
		log.Println("Advertencia: no se pudo crear el índice único de turnos abiertos:", err)
	}
}
