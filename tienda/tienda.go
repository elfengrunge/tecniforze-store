// Package tienda une todos los módulos en una sola estructura (Tienda) y
// coordina las operaciones que involucran a varios de ellos, como confirmar
// una compra: revisar stock, crear el pedido, cobrar, facturar y descontar.
//
// Por qué existe: así main.go solo se ocupa del menú (entrada y salida) y las
// reglas de negocio quedan en un lugar que se puede reutilizar en la entrega
// final, cuando el sistema se exponga como servicio web.
package tienda

import (
	"fmt"

	"tecniforze-store/carrito"
	"tecniforze-store/catalogo"
	"tecniforze-store/clientes"
	"tecniforze-store/facturacion"
	"tecniforze-store/inventario"
	"tecniforze-store/pedidos"
	"tecniforze-store/reportes"
)

// Tienda agrupa (composición) un objeto de cada módulo. Sus campos son
// privados; desde fuera se accede con métodos de solo lectura.
type Tienda struct {
	catalogo   *catalogo.Catalogo
	inventario *inventario.Inventario
	clientes   *clientes.Directorio
	carrito    *carrito.Carrito
	pedidos    *pedidos.Gestor
	facturador *facturacion.Facturador
	reportes   *reportes.Generador
	correo     *pedidos.AvisoCorreo
	bodega     *pedidos.AvisoBodega
}

// Nueva crea una tienda vacía con sus notificadores.
func Nueva() *Tienda {
	inv, _ := inventario.NuevoInventario(5) // 5 es válido, el error no puede ocurrir
	correo := pedidos.NuevoAvisoCorreo("ventas@tecniforze.example")
	bodega := pedidos.NuevoAvisoBodega("Jefe de bodega")
	// El gestor recibe los dos notificadores como []Notificador (interfaz).
	gestor := pedidos.NuevoGestor(1001, correo, bodega)
	fac := facturacion.NuevoFacturador("001-001")
	return &Tienda{
		catalogo:   catalogo.NuevoCatalogo(),
		inventario: inv,
		clientes:   clientes.NuevoDirectorio(),
		carrito:    carrito.CrearCarrito(),
		pedidos:    gestor,
		facturador: fac,
		reportes:   reportes.NuevoGenerador(gestor, fac),
		correo:     correo,
		bodega:     bodega,
	}
}

// Accesores a cada módulo.

// Catalogo devuelve el catálogo.
func (t *Tienda) Catalogo() *catalogo.Catalogo { return t.catalogo }

// Inventario devuelve el inventario.
func (t *Tienda) Inventario() *inventario.Inventario { return t.inventario }

// Clientes devuelve el directorio de clientes.
func (t *Tienda) Clientes() *clientes.Directorio { return t.clientes }

// Carrito devuelve el carrito en curso.
func (t *Tienda) Carrito() *carrito.Carrito { return t.carrito }

// Pedidos devuelve el gestor de pedidos.
func (t *Tienda) Pedidos() *pedidos.Gestor { return t.pedidos }

// Facturador devuelve el facturador.
func (t *Tienda) Facturador() *facturacion.Facturador { return t.facturador }

// Reportes devuelve el generador de reportes.
func (t *Tienda) Reportes() *reportes.Generador { return t.reportes }

// Notificadores devuelve los canales de aviso como valores de la interfaz.
func (t *Tienda) Notificadores() []pedidos.Notificador {
	return []pedidos.Notificador{t.correo, t.bodega}
}

// AgregarAlCarrito busca el producto y comprueba que haya stock antes de agregarlo.
func (t *Tienda) AgregarAlCarrito(sku string, cantidad int) error {
	p, err := t.catalogo.Obtener(sku)
	if err != nil {
		return err
	}
	yaEnCarrito := 0
	for _, it := range t.carrito.Items() {
		if it.Producto().SKU() == p.SKU() {
			yaEnCarrito = it.Cantidad()
		}
	}
	if cantidad > 0 && !t.inventario.HayStock(p.SKU(), yaEnCarrito+cantidad) {
		return &inventario.ErrStockInsuficiente{SKU: p.SKU(), Disponible: t.inventario.ConsultarStock(p.SKU()), Solicitado: yaEnCarrito + cantidad}
	}
	return t.carrito.AgregarItem(p, cantidad)
}

// ConfirmarCompra convierte el carrito en pedido y factura. Pasos:
//  1. Validar cliente, carrito y stock de cada línea (antes de tocar nada).
//  2. Crear el pedido en estado "pendiente".
//  3. Cobrar con el MetodoPago y emitir la factura (polimorfismo).
//     Si el cobro falla, el pedido se cancela y se devuelve el error.
//  4. Descontar el inventario y pasar el pedido a "pagado".
//  5. Vaciar el carrito.
func (t *Tienda) ConfirmarCompra(identificacionCliente string, metodo facturacion.MetodoPago) (*pedidos.Pedido, *facturacion.Factura, error) {
	cliente, err := t.clientes.Obtener(identificacionCliente)
	if err != nil {
		return nil, nil, err
	}
	if t.carrito.EstaVacio() {
		return nil, nil, carrito.ErrCarritoVacio
	}
	items := t.carrito.Items()
	for _, it := range items {
		sku := it.Producto().SKU()
		if !t.inventario.HayStock(sku, it.Cantidad()) {
			return nil, nil, &inventario.ErrStockInsuficiente{SKU: sku, Disponible: t.inventario.ConsultarStock(sku), Solicitado: it.Cantidad()}
		}
	}

	pedido, err := t.pedidos.CrearPedido(cliente, items)
	if err != nil {
		return nil, nil, err
	}

	factura, err := t.facturador.GenerarFactura(pedido.Numero(), pedido.Subtotal(), metodo)
	if err != nil {
		// El pago falló: el pedido no puede quedar "pendiente" para siempre.
		_ = t.pedidos.CancelarPedido(pedido.Numero())
		return pedido, nil, err
	}

	for _, it := range items {
		// Ya se verificó el stock en el paso 1, pero se revisa el error igual:
		// nunca se ignora un error que una función puede devolver.
		if err := t.inventario.RegistrarSalida(it.Producto().SKU(), it.Cantidad()); err != nil {
			return pedido, factura, fmt.Errorf("pedido %d facturado pero sin descontar stock: %w", pedido.Numero(), err)
		}
	}
	if err := t.pedidos.CambiarEstado(pedido.Numero(), pedidos.EstadoPagado); err != nil {
		return pedido, factura, err
	}
	t.carrito.VaciarCarrito()
	return pedido, factura, nil
}

// CancelarPedido cancela un pedido. Si ya estaba pagado, además devuelve las
// unidades al inventario y anula la factura, para que los números cuadren.
func (t *Tienda) CancelarPedido(numero int) error {
	p, err := t.pedidos.Obtener(numero)
	if err != nil {
		return err
	}
	estabaPagado := p.Estado() == pedidos.EstadoPagado
	if err := t.pedidos.CancelarPedido(numero); err != nil {
		return err // por ejemplo, *ErrTransicionInvalida si ya fue enviado
	}
	if estabaPagado {
		for _, l := range p.Lineas() {
			if err := t.inventario.RegistrarEntrada(l.SKU, l.Cantidad); err != nil {
				return err
			}
		}
		if f, ok := t.facturador.BuscarPorPedido(numero); ok {
			return t.facturador.AnularFactura(f.Numero())
		}
	}
	return nil
}

// LineaCompra es un producto y su cantidad dentro de una compra directa.
type LineaCompra struct {
	SKU      string
	Cantidad int
}

// ComprarDirecto hace en un solo paso lo que el menú hace en varios: llena el
// carrito con las líneas recibidas y confirma la compra.
//
// Por qué existe (entrega final): en el servicio web cada solicitud HTTP es
// independiente, así que el cliente no "arma" el carrito poco a poco; manda
// todo junto. El carrito se vacía antes y, si algo falla, también después,
// para que una compra rechazada no deje productos para la siguiente.
// ATENCIÓN: no es seguro para concurrencia por sí solo; quien lo llame desde
// varias goroutines debe protegerlo con un candado (lo hace api.Servidor).
func (t *Tienda) ComprarDirecto(idCliente string, lineas []LineaCompra, metodo facturacion.MetodoPago) (*pedidos.Pedido, *facturacion.Factura, error) {
	t.carrito.VaciarCarrito()
	for _, l := range lineas {
		if err := t.AgregarAlCarrito(l.SKU, l.Cantidad); err != nil {
			t.carrito.VaciarCarrito()
			return nil, nil, err
		}
	}
	p, f, err := t.ConfirmarCompra(idCliente, metodo)
	if err != nil {
		t.carrito.VaciarCarrito()
	}
	return p, f, err
}
