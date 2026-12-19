package ventas

import (
	"math"
	"testing"

	"backend/internal/promociones"
)

func intPtr(v int) *int           { return &v }
func floatPtr(v float64) *float64 { return &v }

func TestCalcularDescuentoItem(t *testing.T) {
	casos := []struct {
		nombre   string
		cantidad int
		precio   float64
		promo    promociones.Promocion
		esperado float64
	}{
		{
			nombre:   "NXM 3x2 con 3 unidades",
			cantidad: 3,
			precio:   1000,
			promo:    promociones.Promocion{Tipo: "NXM", Lleva: intPtr(3), Paga: intPtr(2)},
			esperado: 1000,
		},
		{
			nombre:   "NXM 3x2 con 6 unidades",
			cantidad: 6,
			precio:   1000,
			promo:    promociones.Promocion{Tipo: "NXM", Lleva: intPtr(3), Paga: intPtr(2)},
			esperado: 2000,
		},
		{
			nombre:   "NXM sin alcanzar el mínimo",
			cantidad: 2,
			precio:   1000,
			promo:    promociones.Promocion{Tipo: "NXM", Lleva: intPtr(3), Paga: intPtr(2)},
			esperado: 0,
		},
		{
			nombre:   "NXM con datos inválidos",
			cantidad: 5,
			precio:   1000,
			promo:    promociones.Promocion{Tipo: "NXM", Lleva: intPtr(2), Paga: intPtr(2)},
			esperado: 0,
		},
		{
			nombre:   "porcentaje 20 por ciento en 2 unidades",
			cantidad: 2,
			precio:   1000,
			promo:    promociones.Promocion{Tipo: "porcentaje", Descuento: floatPtr(20)},
			esperado: 400,
		},
		{
			nombre:   "porcentaje con descuento cero",
			cantidad: 2,
			precio:   1000,
			promo:    promociones.Promocion{Tipo: "porcentaje", Descuento: floatPtr(0)},
			esperado: 0,
		},
		{
			nombre:   "precio fijo con descuento menor al precio",
			cantidad: 2,
			precio:   1000,
			promo:    promociones.Promocion{Tipo: "precio_fijo", Descuento: floatPtr(800)},
			esperado: 400,
		},
		{
			nombre:   "precio fijo mayor o igual al precio no descuenta",
			cantidad: 2,
			precio:   1000,
			promo:    promociones.Promocion{Tipo: "precio_fijo", Descuento: floatPtr(1000)},
			esperado: 0,
		},
		{
			nombre:   "tipo desconocido no descuenta",
			cantidad: 10,
			precio:   1000,
			promo:    promociones.Promocion{Tipo: "otro"},
			esperado: 0,
		},
		{
			nombre:   "promoción vacía no descuenta",
			cantidad: 10,
			precio:   1000,
			promo:    promociones.Promocion{},
			esperado: 0,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			obtenido := calcularDescuentoItem(caso.cantidad, caso.precio, caso.promo)
			if math.Abs(obtenido-caso.esperado) > 0.0001 {
				t.Errorf("calcularDescuentoItem() = %v; esperado %v", obtenido, caso.esperado)
			}
		})
	}
}
