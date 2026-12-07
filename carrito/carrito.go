// Package carrito maneja la compra en curso de un cliente antes de confirmar el pedido.
package carrito

import (
	"errors"
	"fmt"
	"strings"

	"tecniforze-store/catalogo"
	"tecniforze-store/validacion"
)

// ErrCarritoVacio se devuelve al intentar confirmar una compra sin productos.
var ErrCarritoVacio = errors.New("el carrito está vacío")

// ErrProductoInactivo impide vender un producto retirado del catálogo.
var ErrProductoInactivo = errors.New("el producto está desactivado y no se puede vender")

// Item es una línea del carrito. Guarda un puntero al Producto (composición):
// el carrito no copia los datos del producto, los consulta, así el subtotal
// siempre usa el precio vigente mientras la compra no se confirme.
type Item struct {
	producto *catalogo.Producto
	cantidad int
}

// Producto devuelve el producto de la línea.
func (it Item) Producto() *catalogo.Producto { return it.producto }

// Cantidad devuelve las unidades de la línea.
func (it Item) Cantidad() int { return it.cantidad }

// Total devuelve precio por cantidad de la línea.
func (it Item) Total() float64 { return it.producto.Precio() * float64(it.cantidad) }

// Carrito usa un slice de Item porque importa el orden en que el cliente
// agrega los productos (así se muestra y así sale en el pedido).
type Carrito struct {
	items []Item
}

// CrearCarrito devuelve un carrito vacío para empezar una compra nueva.
func CrearCarrito() *Carrito {
	return &Carrito{}
}

// AgregarItem añade unidades de un producto. Si ya estaba, suma la cantidad
// en la misma línea en lugar de repetirla.
func (c *Carrito) AgregarItem(p *catalogo.Producto, cantidad int) error {
	if p == nil {
		return catalogo.ErrProductoNoExiste
	}
	if err := validacion.Cantidad(cantidad); err != nil {
		return err
	}
	if !p.Activo() {
		return fmt.Errorf("%w: %s", ErrProductoInactivo, p.SKU())
	}
	for i := range c.items {
		if c.items[i].producto.SKU() == p.SKU() {
			c.items[i].cantidad += cantidad
			return nil
		}
	}
	c.items = append(c.items, Item{producto: p, cantidad: cantidad})
	return nil
}

// QuitarItem elimina un producto del carrito; devuelve error si no estaba.
func (c *Carrito) QuitarItem(sku string) error {
	sku = strings.ToUpper(strings.TrimSpace(sku))
	for i, it := range c.items {
		if it.producto.SKU() == sku {
			// Truco común con slices: une lo anterior y lo posterior a la posición i.
			c.items = append(c.items[:i], c.items[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("%w en el carrito: %s", catalogo.ErrProductoNoExiste, sku)
}

// Items devuelve una copia de las líneas: quien la reciba no puede alterar el carrito.
func (c *Carrito) Items() []Item {
	copia := make([]Item, len(c.items))
	copy(copia, c.items)
	return copia
}

// EstaVacio indica si no hay productos.
func (c *Carrito) EstaVacio() bool { return len(c.items) == 0 }

// CalcularSubtotal suma precio por cantidad de todas las líneas.
func (c *Carrito) CalcularSubtotal() float64 {
	total := 0.0
	for _, it := range c.items {
		total += it.Total()
	}
	return total
}

// VaciarCarrito elimina todos los productos.
func (c *Carrito) VaciarCarrito() {
	c.items = nil
}
