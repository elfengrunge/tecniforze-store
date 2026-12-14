// Package api expone Tecniforze Store como servicios web REST con JSON
// (unidad 4: servicios web, serialización y concurrencia).
//
// Por qué un paquete aparte: las reglas de negocio ya viven en tienda y en
// cada módulo. Este paquete solo traduce HTTP <-> objetos: lee el JSON de
// entrada, llama a la Tienda y responde con JSON y un código de estado HTTP.
// Así el menú de consola (main.go) y la API usan exactamente la misma lógica.
package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"tecniforze-store/carrito"
	"tecniforze-store/catalogo"
	"tecniforze-store/clientes"
	"tecniforze-store/facturacion"
	"tecniforze-store/inventario"
	"tecniforze-store/pedidos"
	"tecniforze-store/tienda"
	"tecniforze-store/validacion"
)

// errTipoPago se devuelve cuando el JSON trae un tipo de pago desconocido.
var errTipoPago = validacion.NuevoError("pago.tipo", "use tarjeta, transferencia o efectivo")

// Servidor agrupa la tienda, el candado y el enrutador.
//
// CONCURRENCIA: net/http atiende CADA solicitud en su propia goroutine. Si dos
// clientes compran el último tóner al mismo tiempo, las dos goroutines leerían
// "stock = 1" y ambas venderían: condición de carrera. Además los maps de Go no
// soportan lectura y escritura simultáneas (el programa entra en pánico).
// Por eso toda operación sobre la tienda pasa por mu (sync.Mutex): solo una
// goroutine a la vez toca los datos; las demás esperan su turno.
//
// Decisión: se eligió un Mutex único (y no uno por módulo) porque una compra
// toca catálogo, inventario, pedidos y facturas en un solo paso; con varios
// candados habría riesgo de interbloqueo (deadlock). Las operaciones duran
// microsegundos, así que la espera es imperceptible.
type Servidor struct {
	mu     sync.Mutex
	tienda *tienda.Tienda
	rutas  *http.ServeMux
	inicio time.Time
}

// NuevoServidor registra los servicios y devuelve el servidor listo para usar
// con http.ListenAndServe o con httptest en las pruebas.
func NuevoServidor(t *tienda.Tienda) *Servidor {
	s := &Servidor{tienda: t, rutas: http.NewServeMux(), inicio: time.Now()}
	s.registrarRutas()
	return s
}

// registrarRutas usa el enrutador de Go 1.22+, que acepta "MÉTODO /ruta/{param}".
// Si llega otro método, net/http responde 405 automáticamente.
func (s *Servidor) registrarRutas() {
	s.rutas.HandleFunc("GET /api/salud", s.salud)
	// Catálogo
	s.rutas.HandleFunc("GET /api/productos", s.listarProductos)
	s.rutas.HandleFunc("GET /api/productos/{sku}", s.obtenerProducto)
	s.rutas.HandleFunc("POST /api/productos", s.crearProducto)
	s.rutas.HandleFunc("PUT /api/productos/{sku}/precio", s.cambiarPrecio)
	// Inventario
	s.rutas.HandleFunc("POST /api/inventario/{sku}/entradas", s.registrarEntrada)
	// Clientes
	s.rutas.HandleFunc("GET /api/clientes", s.listarClientes)
	s.rutas.HandleFunc("POST /api/clientes", s.crearCliente)
	// Pedidos (compra completa)
	s.rutas.HandleFunc("POST /api/pedidos", s.crearPedido)
	s.rutas.HandleFunc("GET /api/pedidos", s.listarPedidos)
	s.rutas.HandleFunc("GET /api/pedidos/{numero}", s.obtenerPedido)
	s.rutas.HandleFunc("PUT /api/pedidos/{numero}/estado", s.cambiarEstado)
	s.rutas.HandleFunc("DELETE /api/pedidos/{numero}", s.cancelarPedido)
	// Facturación y reportes
	s.rutas.HandleFunc("GET /api/facturas", s.listarFacturas)
	s.rutas.HandleFunc("GET /api/reportes/resumen", s.resumen)
}

// ServeHTTP hace que Servidor cumpla la interfaz http.Handler (polimorfismo de
// la biblioteca estándar): http.ListenAndServe acepta cualquier tipo con este
// método. Aquí además se registra cada solicitud en el log.
func (s *Servidor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	inicio := time.Now()
	s.rutas.ServeHTTP(w, r)
	log.Printf("%s %s (%v)", r.Method, r.URL.Path, time.Since(inicio))
}

// ---------------------------------------------------------------------------
// Respuestas JSON y errores (un solo lugar para todo el servicio)
// ---------------------------------------------------------------------------

// responder serializa cualquier valor a JSON con el código indicado.
func (s *Servidor) responder(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false) // que "->" se vea tal cual y no como \u003e
	if err := enc.Encode(v); err != nil {
		log.Println("no se pudo escribir la respuesta:", err)
	}
}

// fallar traduce un error de negocio a un código HTTP.
// errors.As/errors.Is (unidad 3) permiten decidir según el TIPO de error y no
// comparando textos: 400 dato inválido, 404 no existe, 409 conflicto de estado,
// 402 pago rechazado. El cliente web recibe siempre un ErrorJSON.
func (s *Servidor) fallar(w http.ResponseWriter, err error) {
	var errCampo *validacion.ErrorCampo
	var errStock *inventario.ErrStockInsuficiente
	var errEstado *pedidos.ErrTransicionInvalida
	cuerpo := ErrorJSON{Error: err.Error()}

	switch {
	case errors.As(err, &errCampo):
		cuerpo.Codigo, cuerpo.Campo = http.StatusBadRequest, errCampo.Campo
	case errors.Is(err, catalogo.ErrProductoNoExiste), errors.Is(err, clientes.ErrClienteNoExiste),
		errors.Is(err, pedidos.ErrPedidoNoExiste), errors.Is(err, inventario.ErrSinRegistro):
		cuerpo.Codigo = http.StatusNotFound
	case errors.As(err, &errStock), errors.As(err, &errEstado),
		errors.Is(err, catalogo.ErrSkuDuplicado), errors.Is(err, clientes.ErrClienteDuplicado),
		errors.Is(err, carrito.ErrProductoInactivo), errors.Is(err, facturacion.ErrFacturaAnulada):
		cuerpo.Codigo = http.StatusConflict
	case errors.Is(err, facturacion.ErrPagoRechazado):
		cuerpo.Codigo = http.StatusPaymentRequired
	default:
		cuerpo.Codigo = http.StatusBadRequest
	}
	s.responder(w, cuerpo.Codigo, cuerpo)
}

// leerJSON decodifica el cuerpo. DisallowUnknownFields rechaza campos que no
// existen (validación de entrada, enfoque de ciberseguridad) y MaxBytesReader
// limita el tamaño para que nadie llene la memoria con un cuerpo gigante.
func (s *Servidor) leerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return validacion.NuevoError("json", "cuerpo inválido: "+err.Error())
	}
	return nil
}

// numeroDeRuta lee {numero} de la URL y lo convierte a entero.
func (s *Servidor) numeroDeRuta(r *http.Request) (int, error) {
	n, err := strconv.Atoi(r.PathValue("numero"))
	if err != nil {
		return 0, validacion.NuevoError("numero", "debe ser un número entero")
	}
	return n, nil
}
