package pgerrors

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

const (
	codigoViolacionUnica = "23505"
	codigoViolacionCheck = "23514"
)

// EsViolacionUnica indica si el error corresponde a una restricción UNIQUE / PK
// violentada (por ejemplo, dos inserciones concurrentes del mismo UUID o dos
// turnos abiertos simultáneos para el mismo usuario).
func EsViolacionUnica(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == codigoViolacionUnica
}

// EsViolacionCheck indica si el error corresponde a una restricción CHECK
// (por ejemplo, stock negativo).
func EsViolacionCheck(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == codigoViolacionCheck
}
