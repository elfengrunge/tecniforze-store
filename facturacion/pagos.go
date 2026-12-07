package facturacion

import (
	"errors"
	"fmt"
	"strings"

	"tecniforze-store/validacion"
)

// MetodoPago es la INTERFAZ principal del sistema (Unidad 3). Todo medio de
// pago debe saber cobrar un monto y decir su nombre. El Facturador recibe un
// MetodoPago y llama a Cobrar sin saber si es tarjeta, transferencia o
// efectivo: así se pueden agregar medios nuevos sin tocar la facturación.
type MetodoPago interface {
	// Cobrar intenta cobrar el monto; devuelve un comprobante o un error.
	Cobrar(monto float64) (string, error)
	// Nombre describe el medio de pago para la factura.
	Nombre() string
}

// Comprobación en tiempo de compilación de las tres implementaciones.
var (
	_ MetodoPago = (*Tarjeta)(nil)
	_ MetodoPago = (*Transferencia)(nil)
	_ MetodoPago = (*Efectivo)(nil)
)

// ErrPagoRechazado agrupa todos los rechazos de cobro; se reconoce con errors.Is.
var ErrPagoRechazado = errors.New("pago rechazado")

// ---------------------------------------------------------------------------
// Implementación 1: tarjeta de crédito
// ---------------------------------------------------------------------------

// Tarjeta guarda SOLO los últimos 4 dígitos. Por qué: en seguridad de pagos
// (norma PCI DSS) el número completo no debe almacenarse si no hace falta.
type Tarjeta struct {
	titular  string
	ultimos4 string
	cupo     float64
}

// NuevaTarjeta valida el número con el algoritmo de Luhn (el dígito de control
// que usan Visa, Mastercard, etc.) antes de aceptarlo.
func NuevaTarjeta(titular, numero string, cupo float64) (*Tarjeta, error) {
	numero = strings.ReplaceAll(numero, " ", "")
	if err := validacion.NombrePersona("titular", titular); err != nil {
		return nil, err
	}
	if len(numero) < 13 || len(numero) > 19 || !luhnValido(numero) {
		return nil, validacion.NuevoError("tarjeta", "número de tarjeta no válido")
	}
	if cupo < 0 {
		return nil, validacion.NuevoError("cupo", "no puede ser negativo")
	}
	return &Tarjeta{titular: titular, ultimos4: numero[len(numero)-4:], cupo: cupo}, nil
}

// luhnValido aplica el algoritmo de Luhn. Se recorre el número de derecha a
// izquierda; cada segundo dígito se duplica y, si pasa de 9, se le resta 9.
// El número es válido si la suma total termina en 0.
func luhnValido(numero string) bool {
	suma := 0
	duplicar := false
	for i := len(numero) - 1; i >= 0; i-- {
		d := int(numero[i] - '0')
		if d < 0 || d > 9 {
			return false
		}
		if duplicar {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		suma += d
		duplicar = !duplicar
	}
	return suma%10 == 0
}

// Nombre cumple MetodoPago.
func (t *Tarjeta) Nombre() string { return "Tarjeta ****" + t.ultimos4 }

// Cupo devuelve el cupo disponible.
func (t Tarjeta) Cupo() float64 { return t.cupo }

// Cobrar cumple MetodoPago: rechaza si el monto supera el cupo disponible.
func (t *Tarjeta) Cobrar(monto float64) (string, error) {
	if monto <= 0 {
		return "", validacion.NuevoError("monto", "debe ser mayor que cero")
	}
	if monto > t.cupo {
		return "", fmt.Errorf("%w: cupo insuficiente en tarjeta ****%s (cupo $%.2f, monto $%.2f)", ErrPagoRechazado, t.ultimos4, t.cupo, monto)
	}
	t.cupo -= monto
	return fmt.Sprintf("autorización TC-%s-%.0f", t.ultimos4, monto*100), nil
}

// ---------------------------------------------------------------------------
// Implementación 2: transferencia bancaria
// ---------------------------------------------------------------------------

// Transferencia representa un depósito o transferencia con número de referencia.
type Transferencia struct {
	banco      string
	referencia string
}

// NuevaTransferencia exige banco y una referencia solo con números.
func NuevaTransferencia(banco, referencia string) (*Transferencia, error) {
	if err := validacion.TextoObligatorio("banco", banco, 40); err != nil {
		return nil, err
	}
	referencia = strings.TrimSpace(referencia)
	if len(referencia) < 6 {
		return nil, validacion.NuevoError("referencia", "debe tener al menos 6 dígitos")
	}
	for _, c := range referencia {
		if c < '0' || c > '9' {
			return nil, validacion.NuevoError("referencia", "solo números")
		}
	}
	return &Transferencia{banco: banco, referencia: referencia}, nil
}

// Nombre cumple MetodoPago.
func (t *Transferencia) Nombre() string { return "Transferencia " + t.banco }

// Cobrar cumple MetodoPago. (Simulación: se da por acreditada.)
func (t *Transferencia) Cobrar(monto float64) (string, error) {
	if monto <= 0 {
		return "", validacion.NuevoError("monto", "debe ser mayor que cero")
	}
	return "referencia " + t.referencia, nil
}

// ---------------------------------------------------------------------------
// Implementación 3: efectivo
// ---------------------------------------------------------------------------

// Efectivo guarda cuánto entregó el cliente para calcular el cambio.
type Efectivo struct {
	entregado float64
}

// NuevoEfectivo crea el pago en efectivo.
func NuevoEfectivo(entregado float64) (*Efectivo, error) {
	if entregado <= 0 {
		return nil, validacion.NuevoError("efectivo", "el valor entregado debe ser mayor que cero")
	}
	return &Efectivo{entregado: entregado}, nil
}

// Nombre cumple MetodoPago.
func (e *Efectivo) Nombre() string { return "Efectivo" }

// Cobrar cumple MetodoPago: rechaza si el dinero entregado no alcanza.
func (e *Efectivo) Cobrar(monto float64) (string, error) {
	if e.entregado < monto {
		return "", fmt.Errorf("%w: faltan $%.2f en efectivo", ErrPagoRechazado, monto-e.entregado)
	}
	return fmt.Sprintf("cambio $%.2f", e.entregado-monto), nil
}
