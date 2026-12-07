// Package facturacion calcula impuestos, cobra por medio de la interfaz
// MetodoPago y emite las facturas de los pedidos.
// Es una simulación: no se conecta al SRI.
package facturacion

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// TasaIVA es el porcentaje de IVA aplicado a las ventas en Ecuador (15 %).
const TasaIVA = 0.15

// Errores centinela de facturación.
var (
	ErrFacturaNoExiste = errors.New("la factura no existe")
	ErrFacturaAnulada  = errors.New("la factura ya estaba anulada")
)

// redondear deja un valor en centavos. Por qué: los float64 acumulan
// decimales (0.1 + 0.2 = 0.30000000000000004) y una factura debe cuadrar al centavo.
func redondear(v float64) float64 { return math.Round(v*100) / 100 }

// CalcularIVA devuelve el valor del impuesto sobre un subtotal.
func CalcularIVA(subtotal float64) float64 { return redondear(subtotal * TasaIVA) }

// CalcularTotal devuelve el subtotal más el IVA.
func CalcularTotal(subtotal float64) float64 { return redondear(subtotal + CalcularIVA(subtotal)) }

// Factura es un comprobante emitido. Todos los campos son privados: una
// factura emitida no se edita, solo se puede anular (como en el SRI).
type Factura struct {
	numero       string
	numeroPedido int
	subtotal     float64
	iva          float64
	total        float64
	metodoPago   string
	comprobante  string
	fecha        time.Time
	anulada      bool
}

// Numero devuelve el número con formato establecimiento-punto-secuencial.
func (f Factura) Numero() string { return f.numero }

// NumeroPedido devuelve el pedido al que pertenece.
func (f Factura) NumeroPedido() int { return f.numeroPedido }

// Total devuelve el total con IVA.
func (f Factura) Total() float64 { return f.total }

// Subtotal devuelve el valor sin IVA.
func (f Factura) Subtotal() float64 { return f.subtotal }

// Fecha devuelve la fecha de emisión.
func (f Factura) Fecha() time.Time { return f.fecha }

// Anulada indica si fue anulada.
func (f Factura) Anulada() bool { return f.anulada }

// String cumple fmt.Stringer.
func (f Factura) String() string {
	estado := "VIGENTE"
	if f.anulada {
		estado = "ANULADA"
	}
	return fmt.Sprintf("%s | pedido %d | subtotal $%.2f + IVA $%.2f = $%.2f | %s (%s) | %s",
		f.numero, f.numeroPedido, f.subtotal, f.iva, f.total, f.metodoPago, f.comprobante, estado)
}

// Facturador emite y guarda las facturas en un slice, porque el orden de
// emisión importa (la numeración debe ser consecutiva y sin huecos).
type Facturador struct {
	establecimiento string
	secuencial      int
	facturas        []*Factura
}

// NuevoFacturador crea el facturador para un establecimiento, ej. "001-001".
func NuevoFacturador(establecimiento string) *Facturador {
	return &Facturador{establecimiento: establecimiento}
}

// GenerarFactura cobra con el MetodoPago recibido y, solo si el cobro sale
// bien, emite la factura. Si el pago se rechaza no se consume número.
func (f *Facturador) GenerarFactura(numeroPedido int, subtotal float64, metodo MetodoPago) (*Factura, error) {
	if subtotal <= 0 {
		return nil, errors.New("el subtotal debe ser mayor que cero")
	}
	if metodo == nil {
		return nil, errors.New("no se indicó un método de pago")
	}
	total := CalcularTotal(subtotal)
	// Llamada polimórfica: Cobrar hace algo distinto según el tipo concreto.
	comprobante, err := metodo.Cobrar(total)
	if err != nil {
		return nil, fmt.Errorf("no se pudo facturar el pedido %d: %w", numeroPedido, err)
	}
	f.secuencial++
	fac := &Factura{
		numero:       fmt.Sprintf("%s-%09d", f.establecimiento, f.secuencial),
		numeroPedido: numeroPedido,
		subtotal:     redondear(subtotal),
		iva:          CalcularIVA(subtotal),
		total:        total,
		metodoPago:   metodo.Nombre(),
		comprobante:  comprobante,
		fecha:        time.Now(),
	}
	f.facturas = append(f.facturas, fac)
	return fac, nil
}

// AnularFactura marca una factura como anulada; no se puede anular dos veces.
func (f *Facturador) AnularFactura(numero string) error {
	for _, fac := range f.facturas {
		if fac.numero == numero {
			if fac.anulada {
				return fmt.Errorf("%w: %s", ErrFacturaAnulada, numero)
			}
			fac.anulada = true
			return nil
		}
	}
	return fmt.Errorf("%w: %s", ErrFacturaNoExiste, numero)
}

// BuscarPorPedido devuelve la factura vigente de un pedido, si existe.
func (f *Facturador) BuscarPorPedido(numeroPedido int) (*Factura, bool) {
	for _, fac := range f.facturas {
		if fac.numeroPedido == numeroPedido && !fac.anulada {
			return fac, true
		}
	}
	return nil, false
}

// ListarFacturas devuelve una copia del slice de facturas emitidas.
func (f *Facturador) ListarFacturas() []*Factura {
	return append([]*Factura(nil), f.facturas...)
}
