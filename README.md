# Tecniforze Store

Sistema de gestión de e-commerce para la venta de equipos copiadores Ricoh, suministros y repuestos.
Proyecto de **Programación Orientada a Objetos** (UIDE, Ingeniería en Ciberseguridad), lenguaje **Go**.

**Estado: Etapa 1 – Planeación del software.** La estructura de paquetes compila y el menú principal funciona.
Varias funciones usan datos de ejemplo; se completarán en las siguientes etapas (estructuras, encapsulación, errores e interfaces).

## Objetivo
Permitir que una empresa de equipos de impresión administre su catálogo, inventario, clientes, pedidos y facturación desde un solo sistema.

## Estructura (módulos del sistema = paquetes de Go)
| Paquete | Responsabilidad |
|---|---|
| `catalogo` | Productos, categorías y precios |
| `inventario` | Existencias y reposición |
| `clientes` | Datos y validación de clientes |
| `carrito` | Compra en curso |
| `pedidos` | Pedidos y su estado |
| `facturacion` | IVA y facturas (simulación, sin SRI) |
| `reportes` | Ventas y productos más vendidos |

El proyecto es **un solo módulo de Go** (`go.mod`: `tecniforze-store`) con un paquete por cada módulo del sistema.

## Paquetes utilizados
Solo la biblioteca estándar de Go: `fmt`, `errors`, `strings`, `bufio`, `os`. No se usan paquetes de terceros.

## Cómo ejecutarlo
```bash
go build ./...   # compila todos los paquetes
go run .         # abre el menú principal
```

## Autor
César Andrés Chari Guamán – Universidad Internacional del Ecuador, paralelo 1-CIB-3A.
