// Package reportes resume las ventas para la toma de decisiones.
package reportes

import "fmt"

// VentasDelMes devuelve el total vendido en un mes y año dados.
func VentasDelMes(mes, anio int) float64 {
	// Etapa 2: se calculará con los pedidos reales.
	fmt.Printf("  [reportes] calculando ventas de %02d/%d\n", mes, anio)
	return 0
}

// ProductosMasVendidos devuelve los n productos con más unidades vendidas.
func ProductosMasVendidos(n int) []string {
	return []string{"SU-010 Toner Ricoh MP 2014 negro", "SU-020 Resma de papel A4 75 g"}[:min(n, 2)]
}

// ClientesFrecuentes devuelve los clientes con más pedidos.
func ClientesFrecuentes(n int) []string {
	return []string{"0990000001001 Imprenta Los Andes S.A."}[:min(n, 1)]
}
