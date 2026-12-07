package tienda

import (
	"tecniforze-store/catalogo"
	"tecniforze-store/facturacion"
)

// NuevaDemo crea una tienda con datos de ejemplo cargados por medio de los
// mismos constructores y métodos que usa el menú. Así los datos de prueba
// también pasan por todas las validaciones. Devuelve error si alguno falla.
func NuevaDemo() (*Tienda, error) {
	t := Nueva()
	// Silenciar y Enviados vienen de la bitácora incrustada en cada notificador.
	t.correo.Silenciar(true)
	t.bodega.Silenciar(true)
	defer t.correo.Silenciar(false) // defer: se ejecuta al salir de la función
	defer t.bodega.Silenciar(false)

	productos := []struct {
		sku, nombre string
		cat         catalogo.Categoria
		precio      float64
		stock       int
	}{
		{"EQ-001", "Copiadora Ricoh MP 2014", catalogo.CategoriaEquipos, 1450.00, 3},
		{"EQ-002", "Multifuncional Ricoh IM 430F", catalogo.CategoriaEquipos, 2380.00, 2},
		{"SU-010", "Toner Ricoh MP 2014 negro", catalogo.CategoriaSuministros, 62.50, 40},
		{"SU-020", "Resma de papel A4 75 g", catalogo.CategoriaSuministros, 4.80, 200},
		{"RE-005", "Unidad de fusor Ricoh", catalogo.CategoriaRepuestos, 180.00, 2},
	}
	for _, p := range productos {
		if err := t.catalogo.AgregarProducto(p.sku, p.nombre, p.cat, p.precio); err != nil {
			return nil, err
		}
		if err := t.inventario.RegistrarEntrada(p.sku, p.stock); err != nil {
			return nil, err
		}
	}

	clientes := [][3]string{
		{"0990000001001", "Imprenta Los Andes S.A.", "compras@losandes.example"},
		{"0912345678", "María Pérez", "maria.perez@example.com"},
		{"1790011223001", "Copias Express Cía. Ltda.", "gerencia@copiasexpress.example"},
	}
	for _, c := range clientes {
		if _, err := t.clientes.RegistrarCliente(c[0], c[1], c[2]); err != nil {
			return nil, err
		}
	}

	// Dos ventas previas para que los reportes tengan datos.
	if err := t.AgregarAlCarrito("SU-010", 6); err != nil {
		return nil, err
	}
	if err := t.AgregarAlCarrito("SU-020", 20); err != nil {
		return nil, err
	}
	transf, err := facturacion.NuevaTransferencia("Banco Pichincha", "4589123")
	if err != nil {
		return nil, err
	}
	if _, _, err := t.ConfirmarCompra("0990000001001", transf); err != nil {
		return nil, err
	}

	if err := t.AgregarAlCarrito("SU-010", 2); err != nil {
		return nil, err
	}
	efectivo, err := facturacion.NuevoEfectivo(150)
	if err != nil {
		return nil, err
	}
	if _, _, err := t.ConfirmarCompra("0912345678", efectivo); err != nil {
		return nil, err
	}
	return t, nil
}
