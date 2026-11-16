// Package catalogo gestiona los productos que se venden en la tienda:
// equipos copiadores Ricoh, suministros (tóner, papel) y repuestos.
package catalogo

import (
	"errors"
	"fmt"
	"strings"
)

// Categorías válidas del catálogo.
const (
	CategoriaEquipos     = "equipos"
	CategoriaSuministros = "suministros"
	CategoriaRepuestos   = "repuestos"
)

// productos de ejemplo con el formato "sku|nombre|categoria|precio".
var productos = []string{
	"EQ-001|Copiadora Ricoh MP 2014|equipos|1450.00",
	"SU-010|Toner Ricoh MP 2014 negro|suministros|62.50",
	"SU-020|Resma de papel A4 75 g|suministros|4.80",
	"RE-005|Unidad de fusor Ricoh|repuestos|180.00",
}

// AgregarProducto registra un producto nuevo; devuelve error si los datos no son válidos.
func AgregarProducto(sku, nombre, categoria string, precio float64) error {
	if strings.TrimSpace(sku) == "" || strings.TrimSpace(nombre) == "" {
		return errors.New("el sku y el nombre son obligatorios")
	}
	if categoria != CategoriaEquipos && categoria != CategoriaSuministros && categoria != CategoriaRepuestos {
		return errors.New("categoría no válida")
	}
	if precio <= 0 {
		return errors.New("el precio debe ser mayor que cero")
	}
	productos = append(productos, fmt.Sprintf("%s|%s|%s|%.2f", sku, nombre, categoria, precio))
	return nil
}

// ListarProductos devuelve los productos de una categoría; si está vacía, devuelve todos.
func ListarProductos(categoria string) []string {
	var resultado []string
	for _, p := range productos {
		if categoria == "" || strings.Contains(p, "|"+categoria+"|") {
			resultado = append(resultado, p)
		}
	}
	return resultado
}

// BuscarProducto busca por texto en el sku o el nombre; indica si lo encontró.
func BuscarProducto(termino string) (string, bool) {
	termino = strings.ToLower(termino)
	for _, p := range productos {
		if strings.Contains(strings.ToLower(p), termino) {
			return p, true
		}
	}
	return "", false
}

// ActualizarPrecio cambia el precio de un producto existente.
func ActualizarPrecio(sku string, nuevoPrecio float64) error {
	if nuevoPrecio <= 0 {
		return errors.New("el precio debe ser mayor que cero")
	}
	// Etapa 2: se modificará el producto real cuando se vean estructuras.
	fmt.Printf("  [catalogo] precio de %s actualizado a $%.2f\n", sku, nuevoPrecio)
	return nil
}

// DesactivarProducto retira un producto de la venta sin borrar su historial.
func DesactivarProducto(sku string) error {
	if strings.TrimSpace(sku) == "" {
		return errors.New("el sku es obligatorio")
	}
	fmt.Printf("  [catalogo] producto %s desactivado\n", sku)
	return nil
}
