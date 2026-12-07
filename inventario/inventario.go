// Package inventario controla las existencias de cada producto.
package inventario

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"tecniforze-store/validacion"
)

// ErrStockInsuficiente es un error personalizado que lleva los datos del
// problema (cuánto hay y cuánto se pidió). Con errors.As el menú puede leer
// esos números y mostrarlos, cosa que no se podría con un texto simple.
type ErrStockInsuficiente struct {
	SKU        string
	Disponible int
	Solicitado int
}

// Error cumple la interfaz error.
func (e *ErrStockInsuficiente) Error() string {
	return fmt.Sprintf("stock insuficiente de %s: hay %d y se pidieron %d", e.SKU, e.Disponible, e.Solicitado)
}

// ErrSinRegistro indica que el sku nunca se cargó en el inventario.
var ErrSinRegistro = errors.New("el producto no está registrado en el inventario")

// Inventario guarda las unidades de cada sku en un map (sku -> unidades).
// Los campos son privados: el stock solo cambia con RegistrarEntrada y
// RegistrarSalida, que validan. Así no se puede "inventar" stock.
type Inventario struct {
	existencias map[string]int
	minimo      int
}

// NuevoInventario crea un inventario con el mínimo de reposición indicado.
func NuevoInventario(minimo int) (*Inventario, error) {
	if minimo < 0 {
		return nil, validacion.NuevoError("mínimo", "no puede ser negativo")
	}
	return &Inventario{existencias: make(map[string]int), minimo: minimo}, nil
}

// Minimo devuelve la cantidad mínima antes de alertar reposición.
func (inv Inventario) Minimo() int { return inv.minimo }

// RegistrarEntrada suma unidades al inventario (compra a proveedor).
func (inv *Inventario) RegistrarEntrada(sku string, cantidad int) error {
	if err := validacion.Cantidad(cantidad); err != nil {
		return err
	}
	inv.existencias[strings.ToUpper(strings.TrimSpace(sku))] += cantidad
	return nil
}

// RegistrarSalida descuenta unidades (venta o baja). Si no alcanza el stock
// devuelve *ErrStockInsuficiente y NO descuenta nada.
func (inv *Inventario) RegistrarSalida(sku string, cantidad int) error {
	sku = strings.ToUpper(strings.TrimSpace(sku))
	if err := validacion.Cantidad(cantidad); err != nil {
		return err
	}
	disponible, existe := inv.existencias[sku]
	if !existe {
		return fmt.Errorf("%w: %s", ErrSinRegistro, sku)
	}
	if disponible < cantidad {
		return &ErrStockInsuficiente{SKU: sku, Disponible: disponible, Solicitado: cantidad}
	}
	inv.existencias[sku] = disponible - cantidad
	return nil
}

// ConsultarStock devuelve las unidades disponibles de un producto.
func (inv Inventario) ConsultarStock(sku string) int {
	return inv.existencias[strings.ToUpper(strings.TrimSpace(sku))]
}

// HayStock indica si alcanzan las unidades para un pedido.
func (inv Inventario) HayStock(sku string, cantidad int) bool {
	return cantidad > 0 && inv.ConsultarStock(sku) >= cantidad
}

// ProductosBajoMinimo lista "SKU (unidades)" de los productos que hay que reponer, ordenados.
func (inv Inventario) ProductosBajoMinimo() []string {
	var bajos []string
	for sku, unidades := range inv.existencias {
		if unidades < inv.minimo {
			bajos = append(bajos, fmt.Sprintf("%s (%d)", sku, unidades))
		}
	}
	sort.Strings(bajos)
	return bajos
}
