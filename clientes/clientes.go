// Package clientes administra los datos de las empresas y personas que compran.
package clientes

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"tecniforze-store/validacion"
)

// ErrClienteNoExiste se devuelve cuando no hay un cliente con esa identificación.
var ErrClienteNoExiste = errors.New("el cliente no existe")

// ErrClienteDuplicado se devuelve al registrar una identificación repetida.
var ErrClienteDuplicado = errors.New("ya existe un cliente con esa identificación")

// Cliente representa a quien compra. Campos privados (encapsulación): la
// identificación no se puede cambiar después de crear el cliente, porque es
// la clave con la que se emiten las facturas.
type Cliente struct {
	identificacion string
	nombre         string
	correo         string
}

// NuevoCliente valida y crea un cliente.
func NuevoCliente(identificacion, nombre, correo string) (*Cliente, error) {
	identificacion = strings.TrimSpace(identificacion)
	correo = strings.TrimSpace(correo)
	if err := validacion.Identificacion(identificacion); err != nil {
		return nil, err
	}
	if err := validacion.NombrePersona("nombre", nombre); err != nil {
		return nil, err
	}
	if err := validacion.Correo(correo); err != nil {
		return nil, err
	}
	return &Cliente{identificacion: identificacion, nombre: strings.TrimSpace(nombre), correo: correo}, nil
}

// Identificacion devuelve la cédula o el RUC.
func (c Cliente) Identificacion() string { return c.identificacion }

// Nombre devuelve el nombre o la razón social.
func (c Cliente) Nombre() string { return c.nombre }

// Correo devuelve el correo de contacto.
func (c Cliente) Correo() string { return c.correo }

// Tipo deduce si es persona natural (cédula) o empresa (RUC).
func (c Cliente) Tipo() string {
	if len(c.identificacion) == 13 {
		return "empresa"
	}
	return "persona"
}

// SetCorreo cambia el correo solo si el nuevo es válido (setter con validación).
func (c *Cliente) SetCorreo(nuevo string) error {
	nuevo = strings.TrimSpace(nuevo)
	if err := validacion.Correo(nuevo); err != nil {
		return err
	}
	c.correo = nuevo
	return nil
}

// String cumple fmt.Stringer.
func (c Cliente) String() string {
	return fmt.Sprintf("%-13s %-28s %-8s %s", c.identificacion, c.nombre, c.Tipo(), c.correo)
}

// Directorio es la colección de clientes, indexada por identificación en un map.
type Directorio struct {
	clientes map[string]*Cliente
}

// NuevoDirectorio crea un directorio vacío.
func NuevoDirectorio() *Directorio {
	return &Directorio{clientes: make(map[string]*Cliente)}
}

// ValidarIdentificacion se mantiene de la etapa 1; ahora delega en el paquete validacion.
func ValidarIdentificacion(id string) bool {
	return validacion.Identificacion(id) == nil
}

// RegistrarCliente agrega un cliente nuevo después de validar sus datos.
func (d *Directorio) RegistrarCliente(identificacion, nombre, correo string) (*Cliente, error) {
	c, err := NuevoCliente(identificacion, nombre, correo)
	if err != nil {
		return nil, err
	}
	if _, existe := d.clientes[c.identificacion]; existe {
		return nil, fmt.Errorf("%w: %s", ErrClienteDuplicado, c.identificacion)
	}
	d.clientes[c.identificacion] = c
	return c, nil
}

// Obtener devuelve un cliente por su identificación exacta.
func (d *Directorio) Obtener(identificacion string) (*Cliente, error) {
	c, existe := d.clientes[strings.TrimSpace(identificacion)]
	if !existe {
		return nil, fmt.Errorf("%w: %s", ErrClienteNoExiste, identificacion)
	}
	return c, nil
}

// BuscarCliente busca por parte de la identificación o del nombre.
func (d *Directorio) BuscarCliente(termino string) []*Cliente {
	termino = strings.ToLower(strings.TrimSpace(termino))
	var encontrados []*Cliente
	for _, c := range d.ListarClientes() {
		if strings.Contains(c.identificacion, termino) || strings.Contains(strings.ToLower(c.nombre), termino) {
			encontrados = append(encontrados, c)
		}
	}
	return encontrados
}

// ActualizarContacto cambia el correo de un cliente existente.
func (d *Directorio) ActualizarContacto(identificacion, nuevoCorreo string) error {
	c, err := d.Obtener(identificacion)
	if err != nil {
		return err
	}
	return c.SetCorreo(nuevoCorreo)
}

// ListarClientes devuelve todos los clientes ordenados por nombre (slice nuevo).
func (d *Directorio) ListarClientes() []*Cliente {
	lista := make([]*Cliente, 0, len(d.clientes))
	for _, c := range d.clientes {
		lista = append(lista, c)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].nombre < lista[j].nombre })
	return lista
}
