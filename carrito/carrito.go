// Package carrito maneja la compra en curso de un cliente antes de confirmar el pedido.
package carrito

import "errors"

// items del carrito de ejemplo: sku -> cantidad.
var items = map[string]int{}

// precios de referencia usados para calcular el subtotal (sku -> precio unitario).
var precios = map[string]float64{
	"EQ-001": 1450.00,
	"SU-010": 62.50,
	"SU-020": 4.80,
	"RE-005": 180.00,
}

// CrearCarrito deja el carrito vacío para empezar una compra nueva.
func CrearCarrito() {
	items = map[string]int{}
}

// AgregarItem añade unidades de un producto al carrito.
func AgregarItem(sku string, cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor que cero")
	}
	if _, existe := precios[sku]; !existe {
		return errors.New("producto desconocido")
	}
	items[sku] += cantidad
	return nil
}

// QuitarItem elimina un producto del carrito.
func QuitarItem(sku string) {
	delete(items, sku)
}

// CalcularSubtotal suma precio por cantidad de todos los productos del carrito.
func CalcularSubtotal() float64 {
	total := 0.0
	for sku, cantidad := range items {
		total += precios[sku] * float64(cantidad)
	}
	return total
}

// VaciarCarrito elimina todos los productos del carrito.
func VaciarCarrito() {
	items = map[string]int{}
}
