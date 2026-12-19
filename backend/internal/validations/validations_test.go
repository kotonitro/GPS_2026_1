package validations

import (
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestValidaciones(t *testing.T) {
	v := validator.New()
	if err := v.RegisterValidation("rut_valido", ValidarRUT); err != nil {
		t.Fatalf("no se pudo registrar rut_valido: %v", err)
	}
	if err := v.RegisterValidation("contrasena_segura", ValidarContrasena); err != nil {
		t.Fatalf("no se pudo registrar contrasena_segura: %v", err)
	}
	if err := v.RegisterValidation("telefono_valido", ValidarTelefono); err != nil {
		t.Fatalf("no se pudo registrar telefono_valido: %v", err)
	}

	type casoRUT struct {
		Valor string `validate:"rut_valido"`
	}
	casosRUT := []struct {
		valor  string
		valido bool
	}{
		{"11111111-1", true},
		{"11.111.111-1", true},
		{"11111111-2", false},
		{"123", false},
		{"abcdefgh-9", false},
	}
	for _, caso := range casosRUT {
		err := v.Struct(casoRUT{Valor: caso.valor})
		if (err == nil) != caso.valido {
			t.Errorf("RUT %q: válido=%v; esperado %v (err=%v)", caso.valor, err == nil, caso.valido, err)
		}
	}

	type casoContrasena struct {
		Valor string `validate:"contrasena_segura"`
	}
	casosContrasena := []struct {
		valor  string
		valido bool
	}{
		{"Admin123.", true},
		{"Abcdef1!", true},
		{"sinNumero!", false},
		{"sinEspecial1", false},
		{"Ab1!", false},
	}
	for _, caso := range casosContrasena {
		err := v.Struct(casoContrasena{Valor: caso.valor})
		if (err == nil) != caso.valido {
			t.Errorf("contraseña %q: válida=%v; esperado %v (err=%v)", caso.valor, err == nil, caso.valido, err)
		}
	}

	type casoTelefono struct {
		Valor string `validate:"telefono_valido"`
	}
	casosTelefono := []struct {
		valor  string
		valido bool
	}{
		{"912345678", true},
		{"+56912345678", true},
		{"9 1234 5678", true},
		{"9-1234-5678", true},
		{"12345", false},
		{"abcdefghi", false},
	}
	for _, caso := range casosTelefono {
		err := v.Struct(casoTelefono{Valor: caso.valor})
		if (err == nil) != caso.valido {
			t.Errorf("teléfono %q: válido=%v; esperado %v (err=%v)", caso.valor, err == nil, caso.valido, err)
		}
	}
}
