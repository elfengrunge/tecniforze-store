// Package pedidos registra las compras confirmadas y su estado de entrega.
package pedidos

import (
	"errors"
	"fmt"
)

// Estados posibles de un pedido.
const (
	EstadoPendiente = "pendiente"
	EstadoPagado    = "pagado"
	EstadoEnviado   = "enviado"
	EstadoEntregado = "entregado"
	EstadoCancelado = "cancelado"
)

// pedidos de ejemplo: número -> estado.
var estados = map[int]string{1001: EstadoEnviado}

// siguiente es el número que tendrá el próximo pedido.
var siguiente = 1002

// CrearPedido confirma una compra para un cliente y devuelve el número de pedido.
func CrearPedido(identificacionCliente string, total float64) (int, error) {
	if identificacionCliente == "" || total <= 0 {
		return 0, errors.New("cliente o total no válido")
	}
	numero := siguiente
	siguiente++
	estados[numero] = EstadoPendiente
	return numero, nil
}

// CambiarEstado avanza o modifica el estado de un pedido.
func CambiarEstado(numero int, nuevoEstado string) error {
	if _, existe := estados[numero]; !existe {
		return fmt.Errorf("el pedido %d no existe", numero)
	}
	estados[numero] = nuevoEstado
	return nil
}

// ConsultarPedido devuelve el estado de un pedido.
func ConsultarPedido(numero int) (string, bool) {
	estado, existe := estados[numero]
	return estado, existe
}

// CancelarPedido marca un pedido como cancelado si todavía no fue entregado.
func CancelarPedido(numero int) error {
	estado, existe := estados[numero]
	if !existe {
		return fmt.Errorf("el pedido %d no existe", numero)
	}
	if estado == EstadoEntregado {
		return errors.New("no se puede cancelar un pedido entregado")
	}
	estados[numero] = EstadoCancelado
	return nil
}

// ListarPedidosCliente devuelve los pedidos de un cliente.
func ListarPedidosCliente(identificacionCliente string) []int {
	// Etapa 2: se filtrará por cliente cuando existan estructuras.
	return []int{1001}
}
