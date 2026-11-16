// Package facturacion calcula impuestos y emite las facturas de los pedidos.
// En esta etapa es una simulación: no se conecta al SRI.
package facturacion

import (
	"errors"
	"fmt"
)

// TasaIVA es el porcentaje de IVA aplicado a las ventas.
const TasaIVA = 0.15

// CalcularIVA devuelve el valor del impuesto sobre un subtotal.
func CalcularIVA(subtotal float64) float64 {
	return subtotal * TasaIVA
}

// CalcularTotal devuelve el subtotal más el IVA.
func CalcularTotal(subtotal float64) float64 {
	return subtotal + CalcularIVA(subtotal)
}

// GenerarFactura emite la factura de un pedido y devuelve su número.
func GenerarFactura(numeroPedido int, subtotal float64) (string, error) {
	if subtotal <= 0 {
		return "", errors.New("el subtotal debe ser mayor que cero")
	}
	return fmt.Sprintf("001-001-%09d", numeroPedido), nil
}

// AnularFactura marca una factura como anulada.
func AnularFactura(numeroFactura string) error {
	if numeroFactura == "" {
		return errors.New("el número de factura es obligatorio")
	}
	fmt.Printf("  [facturacion] factura %s anulada\n", numeroFactura)
	return nil
}

// ListarFacturas devuelve las facturas emitidas.
func ListarFacturas() []string {
	return []string{"001-001-000001001"}
}
