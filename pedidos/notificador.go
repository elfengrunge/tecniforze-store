package pedidos

import (
	"errors"
	"fmt"
)

// Notificador es una INTERFAZ (Unidad 3): un contrato que dice QUÉ debe saber
// hacer un canal de avisos, pero no CÓMO. En Go no se escribe "implements":
// cualquier tipo que tenga estos dos métodos con la misma firma ya cumple la
// interfaz automáticamente.
type Notificador interface {
	// Notificar avisa sobre un pedido; cada canal decide a quién y cómo.
	Notificar(p *Pedido, mensaje string) error
	// Canal devuelve el nombre del canal (para mostrar y para el historial).
	Canal() string
}

// Comprobación en tiempo de compilación: si alguien borra o cambia un método
// de AvisoCorreo o AvisoBodega, el programa deja de compilar aquí con un
// mensaje claro, en lugar de fallar cuando ya está en uso.
var (
	_ Notificador = (*AvisoCorreo)(nil)
	_ Notificador = (*AvisoBodega)(nil)
)

// bitacora guarda los mensajes enviados. Se INCRUSTA (embedding) en los dos
// notificadores para no repetir el mismo campo y el mismo método en cada uno:
// AvisoCorreo y AvisoBodega "heredan" Enviados() sin escribirlo dos veces.
type bitacora struct {
	enviados   []string
	silencioso bool
}

// Silenciar evita que los avisos se impriman en pantalla (se siguen guardando).
// Se usa al cargar los datos de ejemplo para no llenar la consola.
func (b *bitacora) Silenciar(si bool) { b.silencioso = si }

// Enviados devuelve una copia de los mensajes enviados por el canal.
func (b *bitacora) Enviados() []string { return append([]string(nil), b.enviados...) }

func (b *bitacora) guardar(linea string) {
	b.enviados = append(b.enviados, linea)
	if !b.silencioso {
		fmt.Println("   ✉", linea)
	}
}

// ---------------------------------------------------------------------------
// Implementación 1: correo al cliente
// ---------------------------------------------------------------------------

// AvisoCorreo simula un correo al cliente en cada cambio del pedido.
// (Simulación: no se conecta a un servidor de correo real.)
type AvisoCorreo struct {
	bitacora  // incrustado
	remitente string
}

// NuevoAvisoCorreo crea el canal de correo con la dirección que envía.
func NuevoAvisoCorreo(remitente string) *AvisoCorreo {
	return &AvisoCorreo{remitente: remitente}
}

// Canal cumple Notificador.
func (a *AvisoCorreo) Canal() string { return "correo" }

// Notificar cumple Notificador: avisa al correo del cliente en todos los casos.
func (a *AvisoCorreo) Notificar(p *Pedido, mensaje string) error {
	if p == nil || p.cliente == nil {
		return errors.New("pedido sin cliente")
	}
	a.guardar(fmt.Sprintf("[correo] %s -> %s: %s", a.remitente, p.cliente.Correo(), mensaje))
	return nil
}

// ---------------------------------------------------------------------------
// Implementación 2: aviso interno a bodega
// ---------------------------------------------------------------------------

// AvisoBodega avisa al personal de bodega, pero SOLO cuando el pedido está
// pagado (hay que despachar) o cancelado (hay que devolver al estante).
// Misma interfaz, comportamiento distinto: eso es polimorfismo.
type AvisoBodega struct {
	bitacora    // incrustado
	responsable string
}

// NuevoAvisoBodega crea el canal interno de bodega.
func NuevoAvisoBodega(responsable string) *AvisoBodega {
	return &AvisoBodega{responsable: responsable}
}

// Canal cumple Notificador.
func (a *AvisoBodega) Canal() string { return "bodega" }

// Notificar cumple Notificador.
func (a *AvisoBodega) Notificar(p *Pedido, _ string) error {
	if p == nil {
		return errors.New("pedido nulo")
	}
	switch p.estado {
	case EstadoPagado:
		a.guardar(fmt.Sprintf("[bodega] %s: preparar despacho del pedido %d (%d línea(s))", a.responsable, p.numero, len(p.lineas)))
	case EstadoCancelado:
		a.guardar(fmt.Sprintf("[bodega] %s: pedido %d cancelado, no despachar", a.responsable, p.numero))
	}
	return nil
}
