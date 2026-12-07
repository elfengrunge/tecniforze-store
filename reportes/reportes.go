// Package reportes resume las ventas para la toma de decisiones.
// Ya no usa datos fijos: calcula con los pedidos y facturas reales del sistema.
package reportes

import (
	"fmt"
	"sort"

	"tecniforze-store/facturacion"
	"tecniforze-store/pedidos"
	"tecniforze-store/validacion"
)

// Generador lee (sin modificar) el gestor de pedidos y el facturador.
type Generador struct {
	pedidos    *pedidos.Gestor
	facturador *facturacion.Facturador
}

// NuevoGenerador crea el generador de reportes.
func NuevoGenerador(g *pedidos.Gestor, f *facturacion.Facturador) *Generador {
	return &Generador{pedidos: g, facturador: f}
}

// conteo es un par nombre-valor auxiliar para ordenar rankings.
type conteo struct {
	clave string
	valor int
}

// top convierte un map de conteos en un slice ordenado de mayor a menor y
// devuelve los n primeros. Los maps de Go no tienen orden, por eso se pasa a slice.
func top(m map[string]int, n int) []string {
	lista := make([]conteo, 0, len(m))
	for k, v := range m {
		lista = append(lista, conteo{k, v})
	}
	sort.Slice(lista, func(i, j int) bool {
		if lista[i].valor == lista[j].valor {
			return lista[i].clave < lista[j].clave
		}
		return lista[i].valor > lista[j].valor
	})
	if n > len(lista) {
		n = len(lista)
	}
	resultado := make([]string, 0, n)
	for _, c := range lista[:n] {
		resultado = append(resultado, fmt.Sprintf("%s (%d)", c.clave, c.valor))
	}
	return resultado
}

// VentasDelMes suma el total de las facturas vigentes de un mes y año.
func (r *Generador) VentasDelMes(mes, anio int) (float64, error) {
	if mes < 1 || mes > 12 {
		return 0, validacion.NuevoError("mes", "debe estar entre 1 y 12")
	}
	total := 0.0
	for _, f := range r.facturador.ListarFacturas() {
		if !f.Anulada() && int(f.Fecha().Month()) == mes && f.Fecha().Year() == anio {
			total += f.Total()
		}
	}
	return total, nil
}

// ProductosMasVendidos devuelve los n productos con más unidades vendidas,
// sin contar los pedidos cancelados.
func (r *Generador) ProductosMasVendidos(n int) ([]string, error) {
	if n <= 0 {
		return nil, validacion.NuevoError("n", "debe ser mayor que cero")
	}
	unidades := make(map[string]int)
	for _, p := range r.pedidos.Listar() {
		if p.Estado() == pedidos.EstadoCancelado {
			continue
		}
		for _, l := range p.Lineas() {
			unidades[l.SKU+" "+l.Nombre] += l.Cantidad
		}
	}
	return top(unidades, n), nil
}

// ClientesFrecuentes devuelve los n clientes con más pedidos no cancelados.
func (r *Generador) ClientesFrecuentes(n int) ([]string, error) {
	if n <= 0 {
		return nil, validacion.NuevoError("n", "debe ser mayor que cero")
	}
	cantidad := make(map[string]int)
	for _, p := range r.pedidos.Listar() {
		if p.Estado() != pedidos.EstadoCancelado {
			cantidad[p.Cliente().Nombre()]++
		}
	}
	return top(cantidad, n), nil
}
