// Package pedidos registra las compras confirmadas, controla su estado de
// entrega y avisa de cada cambio por medio de la interfaz Notificador.
package pedidos

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"tecniforze-store/carrito"
	"tecniforze-store/clientes"
)

// Estado es un tipo propio para que solo se usen los estados definidos aquí.
type Estado string

// Estados posibles de un pedido.
const (
	EstadoPendiente Estado = "pendiente"
	EstadoPagado    Estado = "pagado"
	EstadoEnviado   Estado = "enviado"
	EstadoEntregado Estado = "entregado"
	EstadoCancelado Estado = "cancelado"
)

// transiciones define qué cambios de estado están permitidos (map de slices).
// Por qué: en la etapa 1 CambiarEstado aceptaba cualquier texto; ahora un
// pedido entregado no puede volver a "pendiente" ni uno cancelado "enviarse".
// Es una regla de negocio y también de integridad de los datos.
var transiciones = map[Estado][]Estado{
	EstadoPendiente: {EstadoPagado, EstadoCancelado},
	EstadoPagado:    {EstadoEnviado, EstadoCancelado},
	EstadoEnviado:   {EstadoEntregado},
	EstadoEntregado: {},
	EstadoCancelado: {},
}

// ParseEstado convierte un texto en Estado.
func ParseEstado(texto string) (Estado, error) {
	e := Estado(strings.ToLower(strings.TrimSpace(texto)))
	if _, existe := transiciones[e]; !existe {
		return "", fmt.Errorf("estado desconocido %q", texto)
	}
	return e, nil
}

// ---------------------------------------------------------------------------
// Errores
// ---------------------------------------------------------------------------

// ErrPedidoNoExiste se devuelve al consultar un número inexistente.
var ErrPedidoNoExiste = errors.New("el pedido no existe")

// ErrTransicionInvalida es un error personalizado que dice desde qué estado
// hacia cuál se intentó pasar.
type ErrTransicionInvalida struct {
	Numero int
	Desde  Estado
	Hacia  Estado
}

// Error cumple la interfaz error.
func (e *ErrTransicionInvalida) Error() string {
	return fmt.Sprintf("el pedido %d no puede pasar de %q a %q", e.Numero, e.Desde, e.Hacia)
}

// ---------------------------------------------------------------------------
// Pedido (entidad)
// ---------------------------------------------------------------------------

// Linea es una "foto" del producto al momento de comprar. A diferencia del
// carrito, aquí se COPIAN el nombre y el precio: si mañana el producto sube
// de precio, el pedido ya confirmado no debe cambiar.
type Linea struct {
	SKU      string
	Nombre   string
	Precio   float64
	Cantidad int
}

// Total de la línea.
func (l Linea) Total() float64 { return l.Precio * float64(l.Cantidad) }

// Pedido es una compra confirmada. Sus campos son privados: el estado solo
// cambia a través del Gestor, que valida la transición y notifica.
type Pedido struct {
	numero    int
	cliente   *clientes.Cliente
	lineas    []Linea
	subtotal  float64
	estado    Estado
	fecha     time.Time
	historial []string
}

// Numero devuelve el número del pedido.
func (p Pedido) Numero() int { return p.numero }

// Cliente devuelve quién compró.
func (p Pedido) Cliente() *clientes.Cliente { return p.cliente }

// Subtotal devuelve el valor sin IVA.
func (p Pedido) Subtotal() float64 { return p.subtotal }

// Estado devuelve el estado actual.
func (p Pedido) Estado() Estado { return p.estado }

// Fecha devuelve cuándo se creó.
func (p Pedido) Fecha() time.Time { return p.fecha }

// Lineas devuelve una copia de las líneas del pedido.
func (p Pedido) Lineas() []Linea { return append([]Linea(nil), p.lineas...) }

// Historial devuelve una copia del registro de cambios (quién/qué/cuándo):
// en ciberseguridad esto se llama trazabilidad o pista de auditoría.
func (p Pedido) Historial() []string { return append([]string(nil), p.historial...) }

// String cumple fmt.Stringer.
func (p Pedido) String() string {
	return fmt.Sprintf("Pedido %d | %s | %-10s | subtotal $%.2f | %d línea(s)",
		p.numero, p.cliente.Nombre(), p.estado, p.subtotal, len(p.lineas))
}

// registrar añade una entrada al historial (método privado, solo para este paquete).
func (p *Pedido) registrar(texto string) {
	p.historial = append(p.historial, fmt.Sprintf("%s  %s", time.Now().Format("2006-01-02 15:04:05"), texto))
}

// ---------------------------------------------------------------------------
// Gestor (colección + reglas)
// ---------------------------------------------------------------------------

// Gestor guarda los pedidos en un map por número y recibe un slice de
// Notificador. Gracias a la interfaz, el Gestor no sabe ni le importa si el
// aviso sale por correo, a bodega o por un canal que se agregue mañana.
type Gestor struct {
	pedidos       map[int]*Pedido
	siguiente     int
	notificadores []Notificador
}

// NuevoGestor crea el gestor; los números de pedido empiezan en primerNumero.
func NuevoGestor(primerNumero int, notificadores ...Notificador) *Gestor {
	return &Gestor{pedidos: make(map[int]*Pedido), siguiente: primerNumero, notificadores: notificadores}
}

// CrearPedido confirma la compra de un carrito para un cliente.
func (g *Gestor) CrearPedido(cliente *clientes.Cliente, items []carrito.Item) (*Pedido, error) {
	if cliente == nil {
		return nil, clientes.ErrClienteNoExiste
	}
	if len(items) == 0 {
		return nil, carrito.ErrCarritoVacio
	}
	p := &Pedido{numero: g.siguiente, cliente: cliente, estado: EstadoPendiente, fecha: time.Now()}
	for _, it := range items {
		l := Linea{SKU: it.Producto().SKU(), Nombre: it.Producto().Nombre(), Precio: it.Producto().Precio(), Cantidad: it.Cantidad()}
		p.lineas = append(p.lineas, l)
		p.subtotal += l.Total()
	}
	g.siguiente++
	g.pedidos[p.numero] = p
	p.registrar("pedido creado (pendiente)")
	g.notificar(p, "Su pedido fue registrado")
	return p, nil
}

// Obtener devuelve un pedido por número.
func (g *Gestor) Obtener(numero int) (*Pedido, error) {
	p, existe := g.pedidos[numero]
	if !existe {
		return nil, fmt.Errorf("%w: %d", ErrPedidoNoExiste, numero)
	}
	return p, nil
}

// ConsultarPedido devuelve el estado de un pedido (firma de la etapa 1).
func (g *Gestor) ConsultarPedido(numero int) (Estado, bool) {
	p, err := g.Obtener(numero)
	if err != nil {
		return "", false
	}
	return p.estado, true
}

// CambiarEstado valida que la transición esté permitida, la aplica, la deja
// en el historial y avisa por todos los notificadores.
func (g *Gestor) CambiarEstado(numero int, nuevo Estado) error {
	p, err := g.Obtener(numero)
	if err != nil {
		return err
	}
	permitido := false
	for _, e := range transiciones[p.estado] {
		if e == nuevo {
			permitido = true
			break
		}
	}
	if !permitido {
		return &ErrTransicionInvalida{Numero: numero, Desde: p.estado, Hacia: nuevo}
	}
	p.registrar(fmt.Sprintf("estado: %s -> %s", p.estado, nuevo))
	p.estado = nuevo
	g.notificar(p, fmt.Sprintf("Su pedido %d ahora está %s", p.numero, nuevo))
	return nil
}

// CancelarPedido cancela si la transición lo permite (no entregado ni enviado).
func (g *Gestor) CancelarPedido(numero int) error {
	return g.CambiarEstado(numero, EstadoCancelado)
}

// ListarPedidosCliente devuelve los números de pedido de un cliente, ordenados.
func (g *Gestor) ListarPedidosCliente(identificacionCliente string) []int {
	var numeros []int
	for n, p := range g.pedidos {
		if p.cliente.Identificacion() == identificacionCliente {
			numeros = append(numeros, n)
		}
	}
	sort.Ints(numeros)
	return numeros
}

// Listar devuelve todos los pedidos ordenados por número.
func (g *Gestor) Listar() []*Pedido {
	lista := make([]*Pedido, 0, len(g.pedidos))
	for _, p := range g.pedidos {
		lista = append(lista, p)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].numero < lista[j].numero })
	return lista
}

// notificar recorre el slice de interfaces y llama a Notificar en cada una.
// Esto es POLIMORFISMO: la misma llamada se comporta distinto según el tipo
// concreto. Un fallo al notificar no debe deshacer el pedido, por eso el
// error se registra en el historial en lugar de devolverse.
func (g *Gestor) notificar(p *Pedido, mensaje string) {
	for _, n := range g.notificadores {
		if err := n.Notificar(p, mensaje); err != nil {
			p.registrar(fmt.Sprintf("aviso por %s falló: %v", n.Canal(), err))
		}
	}
}
