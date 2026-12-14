// Tecniforze Store: sistema de gestión de e-commerce de equipos copiadores
// Ricoh, suministros y repuestos.
//
// Entrega final: el sistema tiene dos interfaces de uso sobre la MISMA lógica:
//   - go run .        -> menú de consola (unidades 1 a 3)
//   - go run . -web   -> servicios web REST con JSON en :8080 (unidad 4)
//
// Este archivo solo maneja el arranque y el menú: lee lo que escribe el
// usuario, llama a la Tienda y muestra resultados o errores.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"tecniforze-store/api"
	"tecniforze-store/catalogo"
	"tecniforze-store/facturacion"
	"tecniforze-store/inventario"
	"tecniforze-store/pedidos"
	"tecniforze-store/tienda"
	"tecniforze-store/validacion"
)

// lector se comparte entre todas las funciones del menú.
var lector = bufio.NewReader(os.Stdin)

func main() {
	modoWeb := flag.Bool("web", false, "iniciar los servicios web en lugar del menú")
	puerto := flag.String("puerto", "8080", "puerto del servicio web")
	flag.Parse()

	t, err := tienda.NuevaDemo()
	if err != nil {
		// Si los datos de ejemplo no pasan las validaciones, no tiene sentido seguir.
		fmt.Println("No se pudo iniciar la tienda:", err)
		os.Exit(1)
	}
	if *modoWeb {
		iniciarWeb(t, *puerto)
		return
	}

	for {
		fmt.Println("\n========= TECNIFORZE STORE =========")
		fmt.Println("1. Catálogo de productos")
		fmt.Println("2. Inventario")
		fmt.Println("3. Clientes")
		fmt.Println("4. Carrito y compra")
		fmt.Println("5. Pedidos")
		fmt.Println("6. Facturación")
		fmt.Println("7. Reportes")
		fmt.Println("8. Avisos enviados (correo y bodega)")
		fmt.Println("9. Iniciar servicios web (API JSON)")
		fmt.Println("0. Salir")

		switch leer("Elija una opción: ") {
		case "1":
			menuCatalogo(t)
		case "2":
			menuInventario(t)
		case "3":
			menuClientes(t)
		case "4":
			menuCarrito(t)
		case "5":
			menuPedidos(t)
		case "6":
			menuFacturacion(t)
		case "7":
			menuReportes(t)
		case "8":
			mostrarAvisos(t)
		case "9":
			iniciarWeb(t, "8080")
			return
		case "0":
			fmt.Println("Hasta luego.")
			return
		default:
			fmt.Println("Opción no válida, intente de nuevo.")
		}
	}
}

// iniciarWeb publica la tienda como API REST. http.ListenAndServe recibe el
// api.Servidor como http.Handler (interfaz) y atiende cada solicitud en una
// goroutine distinta; el Mutex dentro de api.Servidor protege los datos.
func iniciarWeb(t *tienda.Tienda, puerto string) {
	fmt.Printf("Tecniforze Store API escuchando en http://localhost:%s/api (Ctrl+C para salir)\n", puerto)
	log.Fatal(http.ListenAndServe(":"+puerto, api.NuevoServidor(t)))
}

// ---------------------------------------------------------------------------
// Submenús
// ---------------------------------------------------------------------------

func menuCatalogo(t *tienda.Tienda) {
	fmt.Println("\n-- Catálogo --  1.Listar  2.Agregar  3.Buscar  4.Cambiar precio  5.Desactivar")
	switch leer("Opción: ") {
	case "1":
		texto := leer("Categoría (equipos/suministros/repuestos, Enter = todas): ")
		var cat catalogo.Categoria
		if texto != "" {
			c, err := catalogo.ParseCategoria(texto)
			if err != nil {
				mostrarError(err)
				return
			}
			cat = c
		}
		for _, p := range t.Catalogo().ListarProductos(cat) {
			fmt.Println(" ", p) // usa Producto.String()
		}
	case "2":
		sku := leer("SKU: ")
		nombre := leer("Nombre: ")
		cat, err := catalogo.ParseCategoria(leer("Categoría: "))
		if err != nil {
			mostrarError(err)
			return
		}
		precio, err := leerFloat("Precio: ")
		if err != nil {
			mostrarError(err)
			return
		}
		if err := t.Catalogo().AgregarProducto(sku, nombre, cat, precio); err != nil {
			mostrarError(err)
			return
		}
		fmt.Println("✔ Producto agregado. Recuerde registrar su stock en Inventario.")
	case "3":
		encontrados := t.Catalogo().BuscarProducto(leer("Buscar: "))
		if len(encontrados) == 0 {
			fmt.Println("Sin resultados.")
		}
		for _, p := range encontrados {
			fmt.Println(" ", p)
		}
	case "4":
		sku := leer("SKU: ")
		precio, err := leerFloat("Nuevo precio: ")
		if err == nil {
			err = t.Catalogo().ActualizarPrecio(sku, precio)
		}
		informar(err, "Precio actualizado.")
	case "5":
		informar(t.Catalogo().DesactivarProducto(leer("SKU: ")), "Producto desactivado.")
	}
}

func menuInventario(t *tienda.Tienda) {
	fmt.Println("\n-- Inventario --  1.Ver stock  2.Registrar entrada  3.Registrar salida  4.Bajo mínimo")
	opcion := leer("Opción: ")
	switch opcion {
	case "1":
		for _, p := range t.Catalogo().ListarProductos("") {
			fmt.Printf("  %-7s %-32s %4d u.\n", p.SKU(), p.Nombre(), t.Inventario().ConsultarStock(p.SKU()))
		}
	case "2", "3":
		sku := leer("SKU: ")
		if _, err := t.Catalogo().Obtener(sku); err != nil {
			mostrarError(err)
			return
		}
		cantidad, err := leerEntero("Cantidad: ")
		if err != nil {
			mostrarError(err)
			return
		}
		// Un método guardado en una variable: se elige entrada o salida y se llama igual.
		operacion := t.Inventario().RegistrarEntrada
		if opcion == "3" {
			operacion = t.Inventario().RegistrarSalida
		}
		informar(operacion(sku, cantidad), fmt.Sprintf("Stock actual de %s: %d", strings.ToUpper(sku), t.Inventario().ConsultarStock(sku)))
	case "4":
		fmt.Printf("Productos bajo el mínimo (%d u.): %v\n", t.Inventario().Minimo(), t.Inventario().ProductosBajoMinimo())
	}
}

func menuClientes(t *tienda.Tienda) {
	fmt.Println("\n-- Clientes --  1.Listar  2.Registrar  3.Buscar  4.Actualizar correo")
	switch leer("Opción: ") {
	case "1":
		for _, c := range t.Clientes().ListarClientes() {
			fmt.Println(" ", c)
		}
	case "2":
		id := leer("Cédula (10) o RUC (13): ")
		nombre := leer("Nombre o razón social: ")
		correo := leer("Correo: ")
		c, err := t.Clientes().RegistrarCliente(id, nombre, correo)
		if err != nil {
			mostrarError(err)
			return
		}
		fmt.Printf("✔ Cliente registrado como %s.\n", c.Tipo())
	case "3":
		for _, c := range t.Clientes().BuscarCliente(leer("Buscar: ")) {
			fmt.Println(" ", c)
		}
	case "4":
		informar(t.Clientes().ActualizarContacto(leer("Identificación: "), leer("Nuevo correo: ")), "Correo actualizado.")
	}
}

func menuCarrito(t *tienda.Tienda) {
	fmt.Println("\n-- Carrito --  1.Ver  2.Agregar producto  3.Quitar producto  4.Vaciar  5.Confirmar compra")
	switch leer("Opción: ") {
	case "1":
		verCarrito(t)
	case "2":
		sku := leer("SKU: ")
		cantidad, err := leerEntero("Cantidad: ")
		if err == nil {
			err = t.AgregarAlCarrito(sku, cantidad)
		}
		if err == nil {
			verCarrito(t)
			return
		}
		mostrarError(err)
	case "3":
		informar(t.Carrito().QuitarItem(leer("SKU: ")), "Producto quitado.")
	case "4":
		t.Carrito().VaciarCarrito()
		fmt.Println("✔ Carrito vacío.")
	case "5":
		confirmarCompra(t)
	}
}

func menuPedidos(t *tienda.Tienda) {
	fmt.Println("\n-- Pedidos --  1.Listar  2.Consultar (con historial)  3.Cambiar estado  4.Cancelar  5.Pedidos de un cliente")
	switch leer("Opción: ") {
	case "1":
		for _, p := range t.Pedidos().Listar() {
			fmt.Println(" ", p)
		}
	case "2":
		n, err := leerEntero("Número de pedido: ")
		if err != nil {
			mostrarError(err)
			return
		}
		p, err := t.Pedidos().Obtener(n)
		if err != nil {
			mostrarError(err)
			return
		}
		fmt.Println(" ", p)
		for _, l := range p.Lineas() {
			fmt.Printf("     %d x %-32s $%9.2f\n", l.Cantidad, l.Nombre, l.Total())
		}
		fmt.Println("  Historial:")
		for _, h := range p.Historial() {
			fmt.Println("    ", h)
		}
	case "3":
		n, err := leerEntero("Número de pedido: ")
		if err != nil {
			mostrarError(err)
			return
		}
		estado, err := pedidos.ParseEstado(leer("Nuevo estado (pagado/enviado/entregado): "))
		if err != nil {
			mostrarError(err)
			return
		}
		if estado == pedidos.EstadoCancelado {
			fmt.Println("Para cancelar use la opción 4 (devuelve stock y anula factura).")
			return
		}
		informar(t.Pedidos().CambiarEstado(n, estado), "Estado actualizado.")
	case "4":
		n, err := leerEntero("Número de pedido: ")
		if err == nil {
			err = t.CancelarPedido(n)
		}
		informar(err, "Pedido cancelado; si estaba pagado se devolvió el stock y se anuló la factura.")
	case "5":
		fmt.Println("Pedidos:", t.Pedidos().ListarPedidosCliente(leer("Identificación del cliente: ")))
	}
}

func menuFacturacion(t *tienda.Tienda) {
	fmt.Println("\n-- Facturación --  1.Listar facturas  2.Anular factura")
	switch leer("Opción: ") {
	case "1":
		for _, f := range t.Facturador().ListarFacturas() {
			fmt.Println(" ", f)
		}
	case "2":
		informar(t.Facturador().AnularFactura(leer("Número (ej. 001-001-000000001): ")), "Factura anulada.")
	}
}

func menuReportes(t *tienda.Tienda) {
	ahora := time.Now()
	ventas, err := t.Reportes().VentasDelMes(int(ahora.Month()), ahora.Year())
	if err != nil {
		mostrarError(err)
		return
	}
	fmt.Printf("\nVentas de %02d/%d (con IVA, sin anuladas): $%.2f\n", ahora.Month(), ahora.Year(), ventas)
	if top, err := t.Reportes().ProductosMasVendidos(3); err == nil {
		fmt.Println("Productos más vendidos:", top)
	}
	if top, err := t.Reportes().ClientesFrecuentes(3); err == nil {
		fmt.Println("Clientes frecuentes:", top)
	}
}

// conHistorial es una interfaz pequeña definida aquí, donde se usa.
// Con una aserción de tipo (n.(conHistorial)) se pregunta si el notificador
// concreto también sabe devolver sus mensajes enviados.
type conHistorial interface {
	Enviados() []string
}

func mostrarAvisos(t *tienda.Tienda) {
	for _, n := range t.Notificadores() {
		fmt.Printf("\nCanal %s:\n", n.Canal())
		if h, ok := n.(conHistorial); ok {
			for _, linea := range h.Enviados() {
				fmt.Println("  ", linea)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Compra
// ---------------------------------------------------------------------------

func verCarrito(t *tienda.Tienda) {
	if t.Carrito().EstaVacio() {
		fmt.Println("El carrito está vacío.")
		return
	}
	for _, it := range t.Carrito().Items() {
		fmt.Printf("  %d x %-32s $%9.2f\n", it.Cantidad(), it.Producto().Nombre(), it.Total())
	}
	sub := t.Carrito().CalcularSubtotal()
	fmt.Printf("  Subtotal $%.2f + IVA $%.2f = TOTAL $%.2f\n", sub, facturacion.CalcularIVA(sub), facturacion.CalcularTotal(sub))
}

// elegirMetodoPago construye el medio de pago que elija el usuario. Devuelve
// la INTERFAZ MetodoPago: a partir de aquí el resto del código no sabe qué
// tipo concreto es.
func elegirMetodoPago() (facturacion.MetodoPago, error) {
	switch leer("Método de pago (1.Tarjeta 2.Transferencia 3.Efectivo): ") {
	case "1":
		titular := leer("Titular: ")
		numero := leer("Número de tarjeta (prueba: 4111 1111 1111 1111): ")
		cupo, err := leerFloat("Cupo disponible: ")
		if err != nil {
			return nil, err
		}
		return facturacion.NuevaTarjeta(titular, numero, cupo)
	case "2":
		return facturacion.NuevaTransferencia(leer("Banco: "), leer("Número de referencia: "))
	case "3":
		monto, err := leerFloat("Valor entregado: ")
		if err != nil {
			return nil, err
		}
		return facturacion.NuevoEfectivo(monto)
	}
	return nil, validacion.NuevoError("método de pago", "elija 1, 2 o 3")
}

func confirmarCompra(t *tienda.Tienda) {
	verCarrito(t)
	if t.Carrito().EstaVacio() {
		return
	}
	id := leer("Identificación del cliente: ")
	metodo, err := elegirMetodoPago()
	if err != nil {
		mostrarError(err)
		return
	}
	pedido, factura, err := t.ConfirmarCompra(id, metodo)
	if err != nil {
		mostrarError(err)
		if pedido != nil {
			fmt.Printf("   (El pedido %d quedó %s.)\n", pedido.Numero(), pedido.Estado())
		}
		return
	}
	fmt.Println("✔ Compra confirmada")
	fmt.Println("  ", pedido)
	fmt.Println("  ", factura)
}

// ---------------------------------------------------------------------------
// Entrada y errores
// ---------------------------------------------------------------------------

// leer muestra un mensaje y devuelve lo que escribe el usuario, sin espacios.
func leer(mensaje string) string {
	fmt.Print(mensaje)
	texto, _ := lector.ReadString('\n')
	return strings.TrimSpace(texto)
}

// leerEntero convierte la entrada a int; si no es un número devuelve un ErrorCampo.
func leerEntero(mensaje string) (int, error) {
	n, err := strconv.Atoi(leer(mensaje))
	if err != nil {
		return 0, validacion.NuevoError("número", "escriba un número entero")
	}
	return n, nil
}

// leerFloat acepta coma o punto decimal (en Ecuador se usa mucho la coma).
func leerFloat(mensaje string) (float64, error) {
	v, err := strconv.ParseFloat(strings.ReplaceAll(leer(mensaje), ",", "."), 64)
	if err != nil {
		return 0, validacion.NuevoError("valor", "escriba un número, por ejemplo 62.50")
	}
	return v, nil
}

// informar muestra el error si lo hay o el mensaje de éxito si no.
func informar(err error, exito string) {
	if err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("✔", exito)
}

// mostrarError es el punto central de manejo de errores del menú.
// errors.As pregunta si el error (o alguno que envuelve) es de un tipo
// personalizado y extrae sus datos; errors.Is compara con errores centinela.
// Así cada tipo de problema recibe un mensaje y una sugerencia adecuados.
func mostrarError(err error) {
	var errCampo *validacion.ErrorCampo
	var errStock *inventario.ErrStockInsuficiente
	var errEstado *pedidos.ErrTransicionInvalida

	switch {
	case errors.As(err, &errCampo):
		fmt.Printf("✘ Revise el campo %q: %s.\n", errCampo.Campo, errCampo.Motivo)
	case errors.As(err, &errStock):
		fmt.Printf("✘ No hay suficiente %s: disponibles %d, solicitadas %d.\n", errStock.SKU, errStock.Disponible, errStock.Solicitado)
	case errors.As(err, &errEstado):
		fmt.Printf("✘ Cambio no permitido: el pedido %d está %s y no puede pasar a %s.\n", errEstado.Numero, errEstado.Desde, errEstado.Hacia)
	case errors.Is(err, facturacion.ErrPagoRechazado):
		fmt.Println("✘ El pago fue rechazado:", err)
	case errors.Is(err, catalogo.ErrProductoNoExiste):
		fmt.Println("✘", err, "(use Catálogo > Listar para ver los SKU)")
	default:
		fmt.Println("✘ Error:", err)
	}
}
