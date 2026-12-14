package api

import (
	"fmt"
	"net/http"
	"time"

	"tecniforze-store/catalogo"
	"tecniforze-store/pedidos"
	"tecniforze-store/tienda"
)

// Cada método de este archivo es un servicio web (handler). Todos siguen el
// mismo patrón:
//  1. Leer y validar la entrada (ruta, parámetros o JSON) SIN tomar el candado.
//  2. s.mu.Lock() + defer s.mu.Unlock(): sección crítica sobre la tienda.
//  3. Copiar el resultado a un DTO y responder JSON.
// El defer garantiza que el candado se libere aunque haya un return temprano
// por error; olvidar un Unlock dejaría colgado todo el servidor.

// salud responde si el servicio está vivo (útil para monitoreo).
// GET /api/salud
func (s *Servidor) salud(w http.ResponseWriter, _ *http.Request) {
	s.responder(w, http.StatusOK, map[string]string{
		"estado": "ok", "servicio": "Tecniforze Store API", "activo_desde": s.inicio.Format(time.RFC3339),
	})
}

// listarProductos devuelve el catálogo, opcionalmente filtrado por categoría.
// GET /api/productos?categoria=suministros
func (s *Servidor) listarProductos(w http.ResponseWriter, r *http.Request) {
	var cat catalogo.Categoria
	if texto := r.URL.Query().Get("categoria"); texto != "" {
		c, err := catalogo.ParseCategoria(texto)
		if err != nil {
			s.fallar(w, err)
			return
		}
		cat = c
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lista := []ProductoJSON{} // vacío y no nil: así el JSON es [] y no null
	for _, p := range s.tienda.Catalogo().ListarProductos(cat) {
		lista = append(lista, NuevoProductoJSON(p, s.tienda.Inventario().ConsultarStock(p.SKU())))
	}
	s.responder(w, http.StatusOK, lista)
}

// obtenerProducto devuelve un producto con su stock.
// GET /api/productos/{sku}
func (s *Servidor) obtenerProducto(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.tienda.Catalogo().Obtener(r.PathValue("sku"))
	if err != nil {
		s.fallar(w, err)
		return
	}
	s.responder(w, http.StatusOK, NuevoProductoJSON(p, s.tienda.Inventario().ConsultarStock(p.SKU())))
}

// crearProducto agrega un producto al catálogo y registra su stock inicial.
// POST /api/productos  {"sku","nombre","categoria","precio","stock"}
func (s *Servidor) crearProducto(w http.ResponseWriter, r *http.Request) {
	var in SolicitudProducto
	if err := s.leerJSON(w, r, &in); err != nil {
		s.fallar(w, err)
		return
	}
	cat, err := catalogo.ParseCategoria(in.Categoria)
	if err != nil {
		s.fallar(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.tienda.Catalogo().AgregarProducto(in.SKU, in.Nombre, cat, in.Precio); err != nil {
		s.fallar(w, err)
		return
	}
	p, _ := s.tienda.Catalogo().Obtener(in.SKU) // recién creado: no puede fallar
	if in.Stock > 0 {
		if err := s.tienda.Inventario().RegistrarEntrada(p.SKU(), in.Stock); err != nil {
			s.fallar(w, err)
			return
		}
	}
	s.responder(w, http.StatusCreated, NuevoProductoJSON(p, s.tienda.Inventario().ConsultarStock(p.SKU())))
}

// cambiarPrecio actualiza el precio; el setter del producto valida el valor.
// PUT /api/productos/{sku}/precio  {"precio": 59.90}
func (s *Servidor) cambiarPrecio(w http.ResponseWriter, r *http.Request) {
	var in SolicitudPrecio
	if err := s.leerJSON(w, r, &in); err != nil {
		s.fallar(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sku := r.PathValue("sku")
	if err := s.tienda.Catalogo().ActualizarPrecio(sku, in.Precio); err != nil {
		s.fallar(w, err)
		return
	}
	p, _ := s.tienda.Catalogo().Obtener(sku)
	s.responder(w, http.StatusOK, NuevoProductoJSON(p, s.tienda.Inventario().ConsultarStock(p.SKU())))
}

// registrarEntrada suma unidades al inventario (llegó mercadería).
// POST /api/inventario/{sku}/entradas  {"cantidad": 10}
func (s *Servidor) registrarEntrada(w http.ResponseWriter, r *http.Request) {
	var in SolicitudEntrada
	if err := s.leerJSON(w, r, &in); err != nil {
		s.fallar(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.tienda.Catalogo().Obtener(r.PathValue("sku"))
	if err == nil {
		err = s.tienda.Inventario().RegistrarEntrada(p.SKU(), in.Cantidad)
	}
	if err != nil {
		s.fallar(w, err)
		return
	}
	s.responder(w, http.StatusOK, NuevoProductoJSON(p, s.tienda.Inventario().ConsultarStock(p.SKU())))
}

// listarClientes devuelve todos los clientes.
// GET /api/clientes
func (s *Servidor) listarClientes(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lista := []ClienteJSON{}
	for _, c := range s.tienda.Clientes().ListarClientes() {
		lista = append(lista, NuevoClienteJSON(c))
	}
	s.responder(w, http.StatusOK, lista)
}

// crearCliente registra un cliente; se valida cédula/RUC y correo.
// POST /api/clientes  {"identificacion","nombre","correo"}
func (s *Servidor) crearCliente(w http.ResponseWriter, r *http.Request) {
	var in SolicitudCliente
	if err := s.leerJSON(w, r, &in); err != nil {
		s.fallar(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.tienda.Clientes().RegistrarCliente(in.Identificacion, in.Nombre, in.Correo)
	if err != nil {
		s.fallar(w, err)
		return
	}
	s.responder(w, http.StatusCreated, NuevoClienteJSON(c))
}

// crearPedido hace una compra completa: valida stock, crea el pedido, cobra con
// el método de pago (interfaz polimórfica), factura y descuenta inventario.
// POST /api/pedidos  {"cliente","items":[{"sku","cantidad"}],"pago":{"tipo",...}}
//
// Es el servicio donde el Mutex es indispensable: sin él, dos compras
// simultáneas del último producto podrían venderlo dos veces (ver la prueba
// TestComprasConcurrentesNoSobrevenden).
func (s *Servidor) crearPedido(w http.ResponseWriter, r *http.Request) {
	var in SolicitudCompra
	if err := s.leerJSON(w, r, &in); err != nil {
		s.fallar(w, err)
		return
	}
	metodo, err := in.Pago.ConstruirMetodo()
	if err != nil {
		s.fallar(w, err)
		return
	}
	lineas := make([]tienda.LineaCompra, 0, len(in.Items))
	for _, it := range in.Items {
		lineas = append(lineas, tienda.LineaCompra{SKU: it.SKU, Cantidad: it.Cantidad})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p, f, err := s.tienda.ComprarDirecto(in.Cliente, lineas, metodo)
	if err != nil {
		s.fallar(w, err)
		return
	}
	s.responder(w, http.StatusCreated, map[string]any{
		"pedido": NuevoPedidoJSON(p), "factura": NuevaFacturaJSON(f), "metodo_pago": metodo.Nombre(),
	})
}

// listarPedidos devuelve los pedidos; ?estado=pagado filtra por estado y
// ?cliente=0912345678 por cliente.
// GET /api/pedidos
func (s *Servidor) listarPedidos(w http.ResponseWriter, r *http.Request) {
	filtroEstado := r.URL.Query().Get("estado")
	if filtroEstado != "" {
		if _, err := pedidos.ParseEstado(filtroEstado); err != nil {
			s.fallar(w, err)
			return
		}
	}
	filtroCliente := r.URL.Query().Get("cliente")
	s.mu.Lock()
	defer s.mu.Unlock()
	lista := []PedidoJSON{}
	for _, p := range s.tienda.Pedidos().Listar() {
		if filtroEstado != "" && string(p.Estado()) != filtroEstado {
			continue
		}
		if filtroCliente != "" && p.Cliente().Identificacion() != filtroCliente {
			continue
		}
		lista = append(lista, NuevoPedidoJSON(p))
	}
	s.responder(w, http.StatusOK, lista)
}

// obtenerPedido devuelve un pedido con sus líneas e historial.
// GET /api/pedidos/{numero}
func (s *Servidor) obtenerPedido(w http.ResponseWriter, r *http.Request) {
	n, err := s.numeroDeRuta(r)
	if err != nil {
		s.fallar(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.tienda.Pedidos().Obtener(n)
	if err != nil {
		s.fallar(w, err)
		return
	}
	s.responder(w, http.StatusOK, NuevoPedidoJSON(p))
}

// cambiarEstado avanza el pedido (pagado -> enviado -> entregado). Las
// transiciones inválidas devuelven 409. Cada cambio dispara los Notificadores.
// PUT /api/pedidos/{numero}/estado  {"estado":"enviado"}
func (s *Servidor) cambiarEstado(w http.ResponseWriter, r *http.Request) {
	n, err := s.numeroDeRuta(r)
	if err != nil {
		s.fallar(w, err)
		return
	}
	var in SolicitudEstado
	if err := s.leerJSON(w, r, &in); err != nil {
		s.fallar(w, err)
		return
	}
	estado, err := pedidos.ParseEstado(in.Estado)
	if err != nil {
		s.fallar(w, err)
		return
	}
	if estado == pedidos.EstadoCancelado {
		// Cancelar tiene efectos extra (stock y factura): se hace con DELETE.
		s.fallar(w, fmt.Errorf("para cancelar use DELETE /api/pedidos/%d", n))
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.tienda.Pedidos().CambiarEstado(n, estado); err != nil {
		s.fallar(w, err)
		return
	}
	p, _ := s.tienda.Pedidos().Obtener(n)
	s.responder(w, http.StatusOK, NuevoPedidoJSON(p))
}

// cancelarPedido cancela; si estaba pagado devuelve stock y anula la factura.
// DELETE /api/pedidos/{numero}
func (s *Servidor) cancelarPedido(w http.ResponseWriter, r *http.Request) {
	n, err := s.numeroDeRuta(r)
	if err != nil {
		s.fallar(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.tienda.CancelarPedido(n); err != nil {
		s.fallar(w, err)
		return
	}
	p, _ := s.tienda.Pedidos().Obtener(n)
	s.responder(w, http.StatusOK, NuevoPedidoJSON(p))
}

// listarFacturas devuelve todas las facturas (incluidas las anuladas).
// GET /api/facturas
func (s *Servidor) listarFacturas(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lista := []FacturaJSON{}
	for _, f := range s.tienda.Facturador().ListarFacturas() {
		lista = append(lista, NuevaFacturaJSON(f))
	}
	s.responder(w, http.StatusOK, lista)
}

// resumen devuelve el reporte del mes actual: ventas, más vendidos, clientes
// frecuentes y productos que hay que reponer.
// GET /api/reportes/resumen
func (s *Servidor) resumen(w http.ResponseWriter, _ *http.Request) {
	ahora := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	ventas, err := s.tienda.Reportes().VentasDelMes(int(ahora.Month()), ahora.Year())
	if err != nil {
		s.fallar(w, err)
		return
	}
	// Los reportes de "top" devuelven error si aún no hay ventas: en ese caso
	// se responde con listas vacías en lugar de fallar todo el resumen.
	mas, _ := s.tienda.Reportes().ProductosMasVendidos(3)
	frec, _ := s.tienda.Reportes().ClientesFrecuentes(3)
	s.responder(w, http.StatusOK, ResumenJSON{
		Mes: ahora.Format("2006-01"), VentasConIVA: ventas, MasVendidos: mas, ClientesFrecuentes: frec,
		ProductosBajoMinimo: s.tienda.Inventario().ProductosBajoMinimo(),
	})
}
