package api

import (
	"tecniforze-store/catalogo"
	"tecniforze-store/clientes"
	"tecniforze-store/facturacion"
	"tecniforze-store/pedidos"
)

// Este archivo define los DTO (Data Transfer Objects): structs con etiquetas
// `json:"..."` que se serializan con encoding/json.
//
// Por qué no se serializan directamente Producto, Cliente o Pedido: sus campos
// son privados (encapsulación, unidad 3) y encoding/json solo ve campos
// exportados. En lugar de abrir los campos y romper la encapsulación, cada
// objeto de negocio se copia a un DTO de solo lectura. Así el JSON que ve el
// cliente web es estable aunque cambie la estructura interna.

// ProductoJSON es la vista pública de un producto.
type ProductoJSON struct {
	SKU       string  `json:"sku"`
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
	Activo    bool    `json:"activo"`
	Stock     int     `json:"stock"`
}

// NuevoProductoJSON copia un producto y su stock al DTO.
func NuevoProductoJSON(p *catalogo.Producto, stock int) ProductoJSON {
	return ProductoJSON{SKU: p.SKU(), Nombre: p.Nombre(), Categoria: string(p.Categoria()), Precio: p.Precio(), Activo: p.Activo(), Stock: stock}
}

// ClienteJSON es la vista pública de un cliente.
type ClienteJSON struct {
	Identificacion string `json:"identificacion"`
	Nombre         string `json:"nombre"`
	Correo         string `json:"correo"`
	Tipo           string `json:"tipo"`
}

// NuevoClienteJSON copia un cliente al DTO.
func NuevoClienteJSON(c *clientes.Cliente) ClienteJSON {
	return ClienteJSON{Identificacion: c.Identificacion(), Nombre: c.Nombre(), Correo: c.Correo(), Tipo: c.Tipo()}
}

// LineaJSON es una línea de un pedido.
type LineaJSON struct {
	SKU      string  `json:"sku"`
	Nombre   string  `json:"nombre"`
	Precio   float64 `json:"precio"`
	Cantidad int     `json:"cantidad"`
	Total    float64 `json:"total"`
}

// PedidoJSON es la vista pública de un pedido con su historial.
type PedidoJSON struct {
	Numero    int         `json:"numero"`
	Cliente   string      `json:"cliente"`
	Estado    string      `json:"estado"`
	Subtotal  float64     `json:"subtotal"`
	Fecha     string      `json:"fecha"`
	Lineas    []LineaJSON `json:"lineas"`
	Historial []string    `json:"historial"`
}

// NuevoPedidoJSON copia un pedido al DTO.
func NuevoPedidoJSON(p *pedidos.Pedido) PedidoJSON {
	dto := PedidoJSON{Numero: p.Numero(), Cliente: p.Cliente().Identificacion(), Estado: string(p.Estado()),
		Subtotal: p.Subtotal(), Fecha: p.Fecha().Format("2006-01-02 15:04"), Historial: p.Historial()}
	for _, l := range p.Lineas() {
		dto.Lineas = append(dto.Lineas, LineaJSON{SKU: l.SKU, Nombre: l.Nombre, Precio: l.Precio, Cantidad: l.Cantidad, Total: l.Total()})
	}
	return dto
}

// FacturaJSON es la vista pública de una factura.
type FacturaJSON struct {
	Numero   string  `json:"numero"`
	Pedido   int     `json:"pedido"`
	Subtotal float64 `json:"subtotal"`
	IVA      float64 `json:"iva"`
	Total    float64 `json:"total"`
	Anulada  bool    `json:"anulada"`
}

// NuevaFacturaJSON copia una factura al DTO.
func NuevaFacturaJSON(f *facturacion.Factura) FacturaJSON {
	return FacturaJSON{Numero: f.Numero(), Pedido: f.NumeroPedido(), Subtotal: f.Subtotal(),
		IVA: facturacion.CalcularIVA(f.Subtotal()), Total: f.Total(), Anulada: f.Anulada()}
}

// ---------------------------------------------------------------------------
// Cuerpos de las solicitudes (JSON de entrada)
// ---------------------------------------------------------------------------

// SolicitudProducto es el JSON para crear un producto.
type SolicitudProducto struct {
	SKU       string  `json:"sku"`
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
	Stock     int     `json:"stock"`
}

// SolicitudPrecio es el JSON para cambiar un precio.
type SolicitudPrecio struct {
	Precio float64 `json:"precio"`
}

// SolicitudEntrada es el JSON para registrar mercadería que llega a bodega.
type SolicitudEntrada struct {
	Cantidad int `json:"cantidad"`
}

// SolicitudCliente es el JSON para registrar un cliente.
type SolicitudCliente struct {
	Identificacion string `json:"identificacion"`
	Nombre         string `json:"nombre"`
	Correo         string `json:"correo"`
}

// ItemSolicitud es un producto dentro de una compra.
type ItemSolicitud struct {
	SKU      string `json:"sku"`
	Cantidad int    `json:"cantidad"`
}

// PagoSolicitud describe el medio de pago. Según "tipo" se usan unos campos
// u otros; ConstruirMetodo lo convierte en la interfaz MetodoPago.
type PagoSolicitud struct {
	Tipo       string  `json:"tipo"` // tarjeta | transferencia | efectivo
	Titular    string  `json:"titular,omitempty"`
	Numero     string  `json:"numero,omitempty"`
	Cupo       float64 `json:"cupo,omitempty"`
	Banco      string  `json:"banco,omitempty"`
	Referencia string  `json:"referencia,omitempty"`
	Entregado  float64 `json:"entregado,omitempty"`
}

// ConstruirMetodo es una "fábrica": devuelve la INTERFAZ facturacion.MetodoPago.
// Desde aquí en adelante el servicio no sabe si cobra con tarjeta,
// transferencia o efectivo: eso es polimorfismo (unidad 3) usado en la web.
func (p PagoSolicitud) ConstruirMetodo() (facturacion.MetodoPago, error) {
	switch p.Tipo {
	case "tarjeta":
		return facturacion.NuevaTarjeta(p.Titular, p.Numero, p.Cupo)
	case "transferencia":
		return facturacion.NuevaTransferencia(p.Banco, p.Referencia)
	case "efectivo":
		return facturacion.NuevoEfectivo(p.Entregado)
	}
	return nil, errTipoPago
}

// SolicitudCompra es el JSON para comprar: cliente, productos y pago.
type SolicitudCompra struct {
	Cliente string          `json:"cliente"`
	Items   []ItemSolicitud `json:"items"`
	Pago    PagoSolicitud   `json:"pago"`
}

// SolicitudEstado es el JSON para cambiar el estado de un pedido.
type SolicitudEstado struct {
	Estado string `json:"estado"`
}

// ResumenJSON es el reporte del mes.
type ResumenJSON struct {
	Mes                 string   `json:"mes"`
	VentasConIVA        float64  `json:"ventas_con_iva"`
	MasVendidos         []string `json:"mas_vendidos"`
	ClientesFrecuentes  []string `json:"clientes_frecuentes"`
	ProductosBajoMinimo []string `json:"productos_bajo_minimo"`
}

// ErrorJSON es la forma única en que el servicio informa un error.
type ErrorJSON struct {
	Error  string `json:"error"`
	Campo  string `json:"campo,omitempty"`
	Codigo int    `json:"codigo"`
}
