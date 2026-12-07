// Package catalogo gestiona los productos que se venden en la tienda:
// equipos copiadores Ricoh, suministros (tóner, papel) y repuestos.
//
// Etapa 2: los textos "sku|nombre|..." de la etapa 1 se reemplazan por la
// estructura Producto, con campos privados y métodos (encapsulación).
package catalogo

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"tecniforze-store/validacion"
)

// Categoria es un tipo propio basado en string. Usar un tipo y no un string
// suelto hace que el compilador ayude a no mezclar categorías con otros textos.
type Categoria string

// Categorías válidas del catálogo.
const (
	CategoriaEquipos     Categoria = "equipos"
	CategoriaSuministros Categoria = "suministros"
	CategoriaRepuestos   Categoria = "repuestos"
)

// ErrProductoNoExiste es un error centinela: el código que llama puede
// reconocerlo con errors.Is y decidir qué hacer (por ejemplo, ofrecer crearlo).
var ErrProductoNoExiste = errors.New("el producto no existe en el catálogo")

// ErrSkuDuplicado se devuelve cuando se intenta registrar un sku que ya existe.
var ErrSkuDuplicado = errors.New("ya existe un producto con ese sku")

// ParseCategoria convierte lo que escribe el usuario en una Categoria válida.
func ParseCategoria(texto string) (Categoria, error) {
	c := Categoria(strings.ToLower(strings.TrimSpace(texto)))
	switch c {
	case CategoriaEquipos, CategoriaSuministros, CategoriaRepuestos:
		return c, nil
	}
	return "", validacion.NuevoError("categoría", "use equipos, suministros o repuestos")
}

// ---------------------------------------------------------------------------
// Producto (entidad)
// ---------------------------------------------------------------------------

// Producto representa un artículo a la venta.
// Encapsulación: todos los campos empiezan con minúscula, así que no se
// exportan; desde otro paquete solo se pueden leer con los getters y cambiar
// con métodos que validan. Nadie puede poner un precio negativo "a mano".
type Producto struct {
	sku       string
	nombre    string
	categoria Categoria
	precio    float64
	activo    bool
}

// NuevoProducto es el constructor: valida todos los datos antes de crear el
// producto, de modo que nunca exista un Producto en estado inválido.
func NuevoProducto(sku, nombre string, categoria Categoria, precio float64) (*Producto, error) {
	sku = strings.ToUpper(strings.TrimSpace(sku))
	if err := validacion.TextoObligatorio("sku", sku, 12); err != nil {
		return nil, err
	}
	if err := validacion.TextoObligatorio("nombre", nombre, 60); err != nil {
		return nil, err
	}
	if _, err := ParseCategoria(string(categoria)); err != nil {
		return nil, err
	}
	if err := validacion.Precio(precio); err != nil {
		return nil, err
	}
	return &Producto{sku: sku, nombre: strings.TrimSpace(nombre), categoria: categoria, precio: precio, activo: true}, nil
}

// Getters con receptor por valor: solo leen, no modifican el producto.

// SKU devuelve el código único del producto.
func (p Producto) SKU() string { return p.sku }

// Nombre devuelve el nombre comercial.
func (p Producto) Nombre() string { return p.nombre }

// Categoria devuelve la categoría.
func (p Producto) Categoria() Categoria { return p.categoria }

// Precio devuelve el precio unitario sin IVA.
func (p Producto) Precio() float64 { return p.precio }

// Activo indica si el producto se puede vender.
func (p Producto) Activo() bool { return p.activo }

// SetPrecio usa receptor puntero porque modifica el producto original.
// Valida antes de asignar: si el precio no es válido, el producto no cambia.
func (p *Producto) SetPrecio(nuevo float64) error {
	if err := validacion.Precio(nuevo); err != nil {
		return err
	}
	p.precio = nuevo
	return nil
}

// Desactivar retira el producto de la venta sin borrarlo, para conservar el
// historial de pedidos y facturas que lo mencionan.
func (p *Producto) Desactivar() { p.activo = false }

// String hace que Producto cumpla la interfaz fmt.Stringer de la biblioteca
// estándar: fmt.Println(producto) usa este formato automáticamente.
func (p Producto) String() string {
	estado := ""
	if !p.activo {
		estado = " [INACTIVO]"
	}
	return fmt.Sprintf("%-7s %-32s %-12s $%9.2f%s", p.sku, p.nombre, p.categoria, p.precio, estado)
}

// ---------------------------------------------------------------------------
// Catalogo (colección)
// ---------------------------------------------------------------------------

// Catalogo guarda los productos en un map por sku.
// Por qué un map: la operación más frecuente es buscar por sku (carrito,
// inventario, precios), y el map la resuelve en un paso sin recorrer todo.
type Catalogo struct {
	productos map[string]*Producto
}

// NuevoCatalogo crea un catálogo vacío.
func NuevoCatalogo() *Catalogo {
	return &Catalogo{productos: make(map[string]*Producto)}
}

// Agregar registra un producto ya construido; falla si el sku se repite.
func (c *Catalogo) Agregar(p *Producto) error {
	if p == nil {
		return errors.New("producto nulo")
	}
	if _, existe := c.productos[p.sku]; existe {
		return fmt.Errorf("%w: %s", ErrSkuDuplicado, p.sku)
	}
	c.productos[p.sku] = p
	return nil
}

// AgregarProducto crea y registra un producto en un solo paso (función de la etapa 1).
func (c *Catalogo) AgregarProducto(sku, nombre string, categoria Categoria, precio float64) error {
	p, err := NuevoProducto(sku, nombre, categoria, precio)
	if err != nil {
		return err
	}
	return c.Agregar(p)
}

// Obtener devuelve un producto por sku. El error se "envuelve" con %w para
// añadir el sku al mensaje sin perder el error centinela original.
func (c *Catalogo) Obtener(sku string) (*Producto, error) {
	p, existe := c.productos[strings.ToUpper(strings.TrimSpace(sku))]
	if !existe {
		return nil, fmt.Errorf("%w: %s", ErrProductoNoExiste, sku)
	}
	return p, nil
}

// ListarProductos devuelve los productos de una categoría ordenados por sku;
// con categoría vacía devuelve todos. Devuelve un slice nuevo, así quien lo
// recibe no puede alterar el map interno.
func (c *Catalogo) ListarProductos(categoria Categoria) []*Producto {
	var lista []*Producto
	for _, p := range c.productos {
		if categoria == "" || p.categoria == categoria {
			lista = append(lista, p)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].sku < lista[j].sku })
	return lista
}

// BuscarProducto busca un texto dentro del sku o del nombre (sin distinguir mayúsculas).
func (c *Catalogo) BuscarProducto(termino string) []*Producto {
	termino = strings.ToLower(strings.TrimSpace(termino))
	var encontrados []*Producto
	for _, p := range c.ListarProductos("") {
		if strings.Contains(strings.ToLower(p.sku), termino) || strings.Contains(strings.ToLower(p.nombre), termino) {
			encontrados = append(encontrados, p)
		}
	}
	return encontrados
}

// ActualizarPrecio cambia el precio de un producto existente.
func (c *Catalogo) ActualizarPrecio(sku string, nuevoPrecio float64) error {
	p, err := c.Obtener(sku)
	if err != nil {
		return err
	}
	return p.SetPrecio(nuevoPrecio)
}

// DesactivarProducto retira un producto de la venta.
func (c *Catalogo) DesactivarProducto(sku string) error {
	p, err := c.Obtener(sku)
	if err != nil {
		return err
	}
	p.Desactivar()
	return nil
}
