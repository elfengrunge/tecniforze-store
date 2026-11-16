// Tecniforze Store: sistema de gestión de e-commerce de equipos y suministros de impresión.
// Etapa 1 (planeación): estructura de paquetes y menú principal.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"tecniforze-store/carrito"
	"tecniforze-store/catalogo"
	"tecniforze-store/clientes"
	"tecniforze-store/facturacion"
	"tecniforze-store/inventario"
	"tecniforze-store/pedidos"
	"tecniforze-store/reportes"
)

func main() {
	lector := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== TECNIFORZE STORE ===")
		fmt.Println("1. Catálogo de productos")
		fmt.Println("2. Inventario")
		fmt.Println("3. Clientes")
		fmt.Println("4. Carrito y pedido")
		fmt.Println("5. Facturación")
		fmt.Println("6. Reportes")
		fmt.Println("0. Salir")
		fmt.Print("Elija una opción: ")

		opcion, _ := lector.ReadString('\n')
		opcion = strings.TrimSpace(opcion)

		switch opcion {
		case "1":
			fmt.Println("Productos en catálogo:")
			for _, p := range catalogo.ListarProductos("") {
				fmt.Println(" -", p)
			}
		case "2":
			fmt.Println("Stock de EQ-001:", inventario.ConsultarStock("EQ-001"))
			fmt.Println("Bajo el mínimo:", inventario.ProductosBajoMinimo())
		case "3":
			fmt.Println("Clientes registrados:")
			for _, c := range clientes.ListarClientes() {
				fmt.Println(" -", c)
			}
		case "4":
			carrito.CrearCarrito()
			_ = carrito.AgregarItem("SU-010", 2)
			subtotal := carrito.CalcularSubtotal()
			numero, _ := pedidos.CrearPedido("0990000001001", subtotal)
			fmt.Printf("Pedido %d creado. Subtotal: $%.2f\n", numero, subtotal)
		case "5":
			subtotal := 125.00
			factura, _ := facturacion.GenerarFactura(1001, subtotal)
			fmt.Printf("Factura %s. Subtotal $%.2f + IVA $%.2f = $%.2f\n",
				factura, subtotal, facturacion.CalcularIVA(subtotal), facturacion.CalcularTotal(subtotal))
		case "6":
			fmt.Println("Más vendidos:", reportes.ProductosMasVendidos(2))
		case "0":
			fmt.Println("Hasta luego.")
			return
		default:
			fmt.Println("Opción no válida, intente de nuevo.")
		}
	}
}
