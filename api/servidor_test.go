package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"tecniforze-store/tienda"
)

// Las pruebas usan net/http/httptest: se llama al servidor como si fuera un
// cliente web real, pero en memoria, sin abrir puertos ni el navegador.
// Se ejecutan con:  go test ./...      (y con  go test -race ./...  para que
// el detector de carreras de Go revise la concurrencia).

// nuevoServidorPrueba crea una tienda con los datos de ejemplo.
func nuevoServidorPrueba(t *testing.T) *Servidor {
	t.Helper()
	ti, err := tienda.NuevaDemo()
	if err != nil {
		t.Fatalf("no se pudo crear la tienda de ejemplo: %v", err)
	}
	return NuevoServidor(ti)
}

// pedir envía una solicitud y devuelve la respuesta grabada.
func pedir(t *testing.T, s *Servidor, metodo, ruta string, cuerpo any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if cuerpo != nil {
		if texto, ok := cuerpo.(string); ok {
			buf.WriteString(texto) // permite mandar JSON mal formado a propósito
		} else if err := json.NewEncoder(&buf).Encode(cuerpo); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(metodo, ruta, &buf)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

// decodificar convierte la respuesta JSON en el tipo indicado.
func decodificar[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v\n%s", err, rec.Body.String())
	}
	return v
}

func compraEfectivo(cliente, sku string, cantidad int) SolicitudCompra {
	return SolicitudCompra{Cliente: cliente, Items: []ItemSolicitud{{SKU: sku, Cantidad: cantidad}},
		Pago: PagoSolicitud{Tipo: "efectivo", Entregado: 100000}}
}

// Prueba de tabla: un caso por servicio con su código esperado (éxito y error).
func TestServiciosCodigosHTTP(t *testing.T) {
	casos := []struct {
		nombre, metodo, ruta string
		cuerpo               any
		esperado             int
	}{
		{"salud", "GET", "/api/salud", nil, 200},
		{"listar productos", "GET", "/api/productos", nil, 200},
		{"filtrar categoría", "GET", "/api/productos?categoria=equipos", nil, 200},
		{"categoría inválida", "GET", "/api/productos?categoria=juguetes", nil, 400},
		{"obtener producto", "GET", "/api/productos/EQ-001", nil, 200},
		{"producto inexistente", "GET", "/api/productos/NO-999", nil, 404},
		{"crear producto", "POST", "/api/productos", SolicitudProducto{SKU: "SU-030", Nombre: "Toner Ricoh IM 430 negro", Categoria: "suministros", Precio: 89.9, Stock: 10}, 201},
		{"producto duplicado", "POST", "/api/productos", SolicitudProducto{SKU: "EQ-001", Nombre: "Otra", Categoria: "equipos", Precio: 10}, 409},
		{"precio negativo", "POST", "/api/productos", SolicitudProducto{SKU: "SU-031", Nombre: "X", Categoria: "suministros", Precio: -5}, 400},
		{"JSON mal formado", "POST", "/api/productos", `{"sku": `, 400},
		{"campo desconocido", "POST", "/api/productos", `{"sku":"A","hack":true}`, 400},
		{"cambiar precio", "PUT", "/api/productos/SU-010/precio", SolicitudPrecio{Precio: 59.9}, 200},
		{"precio cero", "PUT", "/api/productos/SU-010/precio", SolicitudPrecio{Precio: 0}, 400},
		{"entrada inventario", "POST", "/api/inventario/RE-005/entradas", SolicitudEntrada{Cantidad: 5}, 200},
		{"entrada negativa", "POST", "/api/inventario/RE-005/entradas", SolicitudEntrada{Cantidad: -1}, 400},
		{"listar clientes", "GET", "/api/clientes", nil, 200},
		{"crear cliente", "POST", "/api/clientes", SolicitudCliente{Identificacion: "0923456789", Nombre: "Juan Torres", Correo: "juan@example.com"}, 201},
		{"cliente duplicado", "POST", "/api/clientes", SolicitudCliente{Identificacion: "0912345678", Nombre: "María Pérez", Correo: "m@example.com"}, 409},
		{"correo inválido", "POST", "/api/clientes", SolicitudCliente{Identificacion: "0934567890", Nombre: "Ana Ruiz", Correo: "no-es-correo"}, 400},
		{"comprar", "POST", "/api/pedidos", compraEfectivo("0912345678", "SU-020", 5), 201},
		{"comprar sin stock", "POST", "/api/pedidos", compraEfectivo("0912345678", "EQ-002", 50), 409},
		{"comprar cliente inexistente", "POST", "/api/pedidos", compraEfectivo("0999999999", "SU-020", 1), 404},
		{"tipo de pago inválido", "POST", "/api/pedidos", SolicitudCompra{Cliente: "0912345678", Items: []ItemSolicitud{{"SU-020", 1}}, Pago: PagoSolicitud{Tipo: "bitcoin"}}, 400},
		{"efectivo insuficiente", "POST", "/api/pedidos", SolicitudCompra{Cliente: "0912345678", Items: []ItemSolicitud{{"EQ-001", 1}}, Pago: PagoSolicitud{Tipo: "efectivo", Entregado: 10}}, 402},
		{"listar pedidos", "GET", "/api/pedidos", nil, 200},
		{"filtrar pedidos", "GET", "/api/pedidos?estado=pagado", nil, 200},
		{"obtener pedido", "GET", "/api/pedidos/1001", nil, 200},
		{"pedido inexistente", "GET", "/api/pedidos/5000", nil, 404},
		{"número no numérico", "GET", "/api/pedidos/abc", nil, 400},
		{"enviar pedido", "PUT", "/api/pedidos/1001/estado", SolicitudEstado{Estado: "enviado"}, 200},
		{"transición inválida", "PUT", "/api/pedidos/1001/estado", SolicitudEstado{Estado: "pagado"}, 409},
		{"cancelar enviado", "DELETE", "/api/pedidos/1001", nil, 409},
		{"cancelar pagado", "DELETE", "/api/pedidos/1002", nil, 200},
		{"listar facturas", "GET", "/api/facturas", nil, 200},
		{"resumen", "GET", "/api/reportes/resumen", nil, 200},
		{"método no permitido", "PATCH", "/api/productos", nil, 405},
	}
	s := nuevoServidorPrueba(t) // un solo servidor: los casos van en orden
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			rec := pedir(t, s, c.metodo, c.ruta, c.cuerpo)
			if rec.Code != c.esperado {
				t.Fatalf("%s %s: código %d, esperado %d\n%s", c.metodo, c.ruta, rec.Code, c.esperado, rec.Body.String())
			}
			if c.esperado != 405 && rec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
				t.Errorf("Content-Type = %q", rec.Header().Get("Content-Type"))
			}
		})
	}
}

// La compra descuenta stock, crea factura con IVA 15 % y deja el pedido pagado.
func TestCompraCompletaJSON(t *testing.T) {
	s := nuevoServidorPrueba(t)
	compra := SolicitudCompra{Cliente: "0990000001001", Items: []ItemSolicitud{{"RE-005", 1}},
		Pago: PagoSolicitud{Tipo: "tarjeta", Titular: "Imprenta Los Andes", Numero: "4111 1111 1111 1111", Cupo: 5000}}
	rec := pedir(t, s, "POST", "/api/pedidos", compra)
	if rec.Code != http.StatusCreated {
		t.Fatalf("código %d: %s", rec.Code, rec.Body.String())
	}
	r := decodificar[struct {
		Pedido  PedidoJSON  `json:"pedido"`
		Factura FacturaJSON `json:"factura"`
		Metodo  string      `json:"metodo_pago"`
	}](t, rec)
	if r.Pedido.Estado != "pagado" || r.Factura.Total != 207 || r.Metodo != "Tarjeta ****1111" {
		t.Fatalf("respuesta inesperada: %+v", r)
	}
	p := decodificar[ProductoJSON](t, pedir(t, s, "GET", "/api/productos/RE-005", nil))
	if p.Stock != 1 {
		t.Fatalf("stock = %d, esperado 1", p.Stock)
	}
	// Cancelar devuelve el stock y anula la factura.
	pedir(t, s, "DELETE", fmt.Sprintf("/api/pedidos/%d", r.Pedido.Numero), nil)
	p = decodificar[ProductoJSON](t, pedir(t, s, "GET", "/api/productos/RE-005", nil))
	if p.Stock != 2 {
		t.Fatalf("tras cancelar, stock = %d, esperado 2", p.Stock)
	}
}

// Una compra rechazada no debe dejar productos en el carrito para la siguiente.
func TestCompraFallidaNoContamina(t *testing.T) {
	s := nuevoServidorPrueba(t)
	pedir(t, s, "POST", "/api/pedidos", SolicitudCompra{Cliente: "0912345678",
		Items: []ItemSolicitud{{"EQ-001", 1}}, Pago: PagoSolicitud{Tipo: "efectivo", Entregado: 1}})
	rec := pedir(t, s, "POST", "/api/pedidos", compraEfectivo("0912345678", "SU-020", 1))
	r := decodificar[struct {
		Pedido PedidoJSON `json:"pedido"`
	}](t, rec)
	if len(r.Pedido.Lineas) != 1 || r.Pedido.Lineas[0].SKU != "SU-020" {
		t.Fatalf("el pedido arrastró líneas de la compra fallida: %+v", r.Pedido.Lineas)
	}
}

// PRUEBA DE CONCURRENCIA: 50 goroutines intentan comprar a la vez 1 unidad del
// producto RE-005, que solo tiene 2 en stock. Con el Mutex deben venderse
// exactamente 2 y las otras 48 recibir 409. Sin el candado, varias goroutines
// verían stock disponible al mismo tiempo y se sobrevendería (o el programa
// fallaría por escritura concurrente en un map).
func TestComprasConcurrentesNoSobrevenden(t *testing.T) {
	s := nuevoServidorPrueba(t)
	const clientes = 50
	var wg sync.WaitGroup
	var mu sync.Mutex // protege el contador de resultados de la propia prueba
	codigos := map[int]int{}

	for i := 0; i < clientes; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := pedir(t, s, "POST", "/api/pedidos", compraEfectivo("0912345678", "RE-005", 1))
			mu.Lock()
			codigos[rec.Code]++
			mu.Unlock()
		}()
	}
	wg.Wait()

	if codigos[http.StatusCreated] != 2 || codigos[http.StatusConflict] != clientes-2 {
		t.Fatalf("resultados = %v; esperado 2 ventas y %d rechazos", codigos, clientes-2)
	}
	p := decodificar[ProductoJSON](t, pedir(t, s, "GET", "/api/productos/RE-005", nil))
	if p.Stock != 0 {
		t.Fatalf("stock final = %d, esperado 0", p.Stock)
	}
}

// Lecturas y escrituras mezcladas en paralelo: el detector -race no debe
// encontrar accesos sin proteger.
func TestLecturasYEscriturasEnParalelo(t *testing.T) {
	s := nuevoServidorPrueba(t)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(3)
		go func() { defer wg.Done(); pedir(t, s, "GET", "/api/productos", nil) }()
		go func() { defer wg.Done(); pedir(t, s, "POST", "/api/inventario/SU-020/entradas", SolicitudEntrada{Cantidad: 1}) }()
		go func() { defer wg.Done(); pedir(t, s, "GET", "/api/reportes/resumen", nil) }()
	}
	wg.Wait()
	p := decodificar[ProductoJSON](t, pedir(t, s, "GET", "/api/productos/SU-020", nil))
	if p.Stock != 200-20+20 {
		t.Fatalf("stock = %d, esperado 200", p.Stock)
	}
}
