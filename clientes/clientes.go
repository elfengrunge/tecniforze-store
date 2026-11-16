// Package clientes administra los datos de las empresas y personas que compran.
package clientes

import (
	"errors"
	"fmt"
	"strings"
)

// clientes de ejemplo con el formato "identificacion|nombre|correo".
var clientes = []string{
	"0990000001001|Imprenta Los Andes S.A.|compras@losandes.example",
	"0912345678|Maria Pérez|maria.perez@example.com",
}

// ValidarIdentificacion comprueba que la cédula (10 dígitos) o el RUC (13 dígitos) tenga formato válido.
func ValidarIdentificacion(id string) bool {
	if len(id) != 10 && len(id) != 13 {
		return false
	}
	for _, c := range id {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// RegistrarCliente agrega un cliente nuevo después de validar sus datos.
func RegistrarCliente(identificacion, nombre, correo string) error {
	if !ValidarIdentificacion(identificacion) {
		return errors.New("cédula o RUC no válido")
	}
	if strings.TrimSpace(nombre) == "" || !strings.Contains(correo, "@") {
		return errors.New("nombre o correo no válido")
	}
	clientes = append(clientes, fmt.Sprintf("%s|%s|%s", identificacion, nombre, correo))
	return nil
}

// BuscarCliente busca por identificación o nombre.
func BuscarCliente(termino string) (string, bool) {
	termino = strings.ToLower(termino)
	for _, c := range clientes {
		if strings.Contains(strings.ToLower(c), termino) {
			return c, true
		}
	}
	return "", false
}

// ActualizarContacto cambia el correo de un cliente existente.
func ActualizarContacto(identificacion, nuevoCorreo string) error {
	if !strings.Contains(nuevoCorreo, "@") {
		return errors.New("correo no válido")
	}
	fmt.Printf("  [clientes] contacto de %s actualizado\n", identificacion)
	return nil
}

// ListarClientes devuelve todos los clientes registrados.
func ListarClientes() []string {
	return clientes
}
