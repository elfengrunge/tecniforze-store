// Package inventario controla las existencias de cada producto.
package inventario

import (
	"errors"
	"fmt"
)

// stockMinimo es la cantidad por debajo de la cual se alerta reposición.
const stockMinimo = 5

// stock de ejemplo: sku -> unidades.
var stock = map[string]int{
	"EQ-001": 3,
	"SU-010": 40,
	"SU-020": 200,
	"RE-005": 2,
}

// RegistrarEntrada suma unidades al inventario (compra a proveedor).
func RegistrarEntrada(sku string, cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor que cero")
	}
	stock[sku] += cantidad
	return nil
}

// RegistrarSalida descuenta unidades (venta o baja); falla si no alcanza el stock.
func RegistrarSalida(sku string, cantidad int) error {
	if !HayStock(sku, cantidad) {
		return fmt.Errorf("stock insuficiente de %s", sku)
	}
	stock[sku] -= cantidad
	return nil
}

// ConsultarStock devuelve las unidades disponibles de un producto.
func ConsultarStock(sku string) int {
	return stock[sku]
}

// HayStock indica si alcanzan las unidades para un pedido.
func HayStock(sku string, cantidad int) bool {
	return cantidad > 0 && stock[sku] >= cantidad
}

// ProductosBajoMinimo lista los productos que necesitan reposición.
func ProductosBajoMinimo() []string {
	var bajos []string
	for sku, unidades := range stock {
		if unidades < stockMinimo {
			bajos = append(bajos, fmt.Sprintf("%s (%d)", sku, unidades))
		}
	}
	return bajos
}
