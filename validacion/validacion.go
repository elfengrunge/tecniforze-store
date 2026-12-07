// Package validacion reúne las reglas para comprobar los datos que entran al
// sistema (cédula, RUC, correo, cantidades y precios) y el tipo de error que
// usan todos los paquetes cuando un dato no es válido.
//
// Por qué existe: desde la ciberseguridad, todo dato que escribe el usuario se
// considera no confiable hasta validarlo (OWASP, validación de entradas). Tener
// las reglas en un solo lugar evita que cada paquete las repita de forma distinta.
package validacion

import (
	"fmt"
	"net/mail"
	"strings"
)

// ErrorCampo es un error personalizado (Unidad 3: manejo de errores).
// Implementa la interfaz error de Go porque tiene el método Error() string.
// Guarda qué campo falló y por qué, para que el menú pueda mostrar un mensaje
// claro con errors.As sin tener que comparar textos.
type ErrorCampo struct {
	Campo  string
	Motivo string
}

// Error cumple la interfaz error.
func (e *ErrorCampo) Error() string {
	return fmt.Sprintf("dato no válido en %q: %s", e.Campo, e.Motivo)
}

// NuevoError crea un ErrorCampo; se devuelve como puntero para poder usar errors.As.
func NuevoError(campo, motivo string) error {
	return &ErrorCampo{Campo: campo, Motivo: motivo}
}

// TextoObligatorio comprueba que un texto no esté vacío ni sea solo espacios,
// y que no supere un largo máximo (evita entradas gigantes).
func TextoObligatorio(campo, valor string, maximo int) error {
	v := strings.TrimSpace(valor)
	if v == "" {
		return NuevoError(campo, "es obligatorio")
	}
	if len(v) > maximo {
		return NuevoError(campo, fmt.Sprintf("supera los %d caracteres", maximo))
	}
	return nil
}

// NombrePersona exige al menos una letra: así no se acepta un nombre como "123".
func NombrePersona(campo, valor string) error {
	if err := TextoObligatorio(campo, valor, 80); err != nil {
		return err
	}
	for _, r := range valor {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || strings.ContainsRune("áéíóúÁÉÍÓÚñÑüÜ", r) {
			return nil
		}
	}
	return NuevoError(campo, "debe contener letras")
}

// Identificacion valida el formato de una cédula (10 dígitos) o un RUC (13 dígitos).
// Además revisa que los dos primeros dígitos sean un código de provincia
// del Ecuador (01 a 24, o 30 para ecuatorianos registrados en el exterior).
func Identificacion(id string) error {
	if len(id) != 10 && len(id) != 13 {
		return NuevoError("identificación", "la cédula tiene 10 dígitos y el RUC 13")
	}
	for _, c := range id {
		if c < '0' || c > '9' {
			return NuevoError("identificación", "solo se permiten números")
		}
	}
	provincia := int(id[0]-'0')*10 + int(id[1]-'0')
	if (provincia < 1 || provincia > 24) && provincia != 30 {
		return NuevoError("identificación", "código de provincia inexistente")
	}
	return nil
}

// Correo valida una dirección con el paquete estándar net/mail.
func Correo(correo string) error {
	direccion, err := mail.ParseAddress(correo)
	// net/mail acepta "ana@correo" (sin dominio completo); por eso además se
	// exige que la parte después de @ tenga un punto, como "correo.com".
	if err != nil || direccion.Address != correo {
		return NuevoError("correo", "formato no válido (ejemplo: nombre@empresa.com)")
	}
	dominio := correo[strings.LastIndex(correo, "@")+1:]
	if !strings.Contains(dominio, ".") || strings.HasPrefix(dominio, ".") || strings.HasSuffix(dominio, ".") {
		return NuevoError("correo", "el dominio debe ser completo (ejemplo: empresa.com)")
	}
	return nil
}

// Cantidad exige un número entero positivo.
func Cantidad(cantidad int) error {
	if cantidad <= 0 {
		return NuevoError("cantidad", "debe ser mayor que cero")
	}
	return nil
}

// Precio exige un valor positivo y con un tope razonable (evita errores de tipeo
// como 1450000 en lugar de 1450).
func Precio(precio float64) error {
	if precio <= 0 {
		return NuevoError("precio", "debe ser mayor que cero")
	}
	if precio > 100000 {
		return NuevoError("precio", "supera el máximo permitido de $100000")
	}
	return nil
}
