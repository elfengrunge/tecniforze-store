# Tecniforze Store

Sistema de gestión de e-commerce para la venta de equipos copiadores Ricoh, suministros y repuestos.
Proyecto de **Programación Orientada a Objetos** (UIDE, Ingeniería en Ciberseguridad, paralelo 1-CIB-3A), lenguaje **Go**.

**Estado: Etapa 2 (Aprendizaje autónomo 2).** El sistema pasó de funciones sueltas con datos de ejemplo (etapa 1) a
**estructuras con constructores y métodos**, con **encapsulación**, **manejo de errores** e **interfaces** usadas de forma polimórfica.

## Cómo ejecutarlo

```bash
go build ./...   # compila todos los paquetes
go vet ./...     # revisión estática
go run .         # abre el menú (carga productos, clientes y dos ventas de ejemplo)
```

Tarjeta de prueba (pasa la validación de Luhn): `4111 1111 1111 1111`.

## Estructura

| Paquete | Responsabilidad | Estructuras principales |
|---|---|---|
| `catalogo` | Productos, categorías y precios | `Producto`, `Catalogo`, tipo `Categoria` |
| `inventario` | Existencias y reposición | `Inventario`, error `ErrStockInsuficiente` |
| `clientes` | Datos y validación de clientes | `Cliente`, `Directorio` |
| `carrito` | Compra en curso | `Carrito`, `Item` |
| `pedidos` | Pedidos, estados y avisos | `Pedido`, `Linea`, `Gestor`, interfaz `Notificador` (`AvisoCorreo`, `AvisoBodega`) |
| `facturacion` | Cobro, IVA 15 % y facturas (simulación, sin SRI) | `Factura`, `Facturador`, interfaz `MetodoPago` (`Tarjeta`, `Transferencia`, `Efectivo`) |
| `reportes` | Ventas del mes, más vendidos, clientes frecuentes | `Generador` |
| `validacion` *(nuevo)* | Reglas de entrada comunes y error `ErrorCampo` | `ErrorCampo` |
| `tienda` *(nuevo)* | Une los módulos y coordina la compra | `Tienda` |

`main.go` solo tiene el menú: lee datos, llama a la `Tienda` y muestra resultados o errores.

## Diagrama de clases

```mermaid
classDiagram
    direction LR
    class Tienda {
        -catalogo Catalogo
        -inventario Inventario
        -clientes Directorio
        -carrito Carrito
        -pedidos Gestor
        -facturador Facturador
        +AgregarAlCarrito(sku, cantidad) error
        +ConfirmarCompra(idCliente, MetodoPago) Pedido, Factura, error
        +CancelarPedido(numero) error
    }
    class Producto {
        -sku string
        -nombre string
        -categoria Categoria
        -precio float64
        -activo bool
        +SetPrecio(float64) error
        +Desactivar()
    }
    class Catalogo {
        -productos map[string]Producto
        +AgregarProducto() error
        +Obtener(sku) Producto, error
        +ListarProductos(cat) []Producto
    }
    class Inventario {
        -existencias map[string]int
        -minimo int
        +RegistrarEntrada(sku, n) error
        +RegistrarSalida(sku, n) error
        +ProductosBajoMinimo() []string
    }
    class Cliente {
        -identificacion string
        -nombre string
        -correo string
        +SetCorreo(string) error
        +Tipo() string
    }
    class Directorio {
        -clientes map[string]Cliente
        +RegistrarCliente() Cliente, error
    }
    class Carrito {
        -items []Item
        +AgregarItem(Producto, n) error
        +CalcularSubtotal() float64
    }
    class Item {
        -producto Producto
        -cantidad int
    }
    class Pedido {
        -numero int
        -cliente Cliente
        -lineas []Linea
        -estado Estado
        -historial []string
    }
    class Gestor {
        -pedidos map[int]Pedido
        -notificadores []Notificador
        +CrearPedido() Pedido, error
        +CambiarEstado(n, Estado) error
    }
    class Notificador {
        <<interface>>
        +Notificar(Pedido, string) error
        +Canal() string
    }
    class bitacora {
        -enviados []string
        +Enviados() []string
    }
    class AvisoCorreo
    class AvisoBodega
    class MetodoPago {
        <<interface>>
        +Cobrar(monto) string, error
        +Nombre() string
    }
    class Tarjeta {
        -ultimos4 string
        -cupo float64
    }
    class Transferencia {
        -banco string
        -referencia string
    }
    class Efectivo {
        -entregado float64
    }
    class Factura {
        -numero string
        -total float64
        -anulada bool
    }
    class Facturador {
        -facturas []Factura
        +GenerarFactura(n, subtotal, MetodoPago) Factura, error
        +AnularFactura(numero) error
    }

    Tienda *-- Catalogo
    Tienda *-- Inventario
    Tienda *-- Directorio
    Tienda *-- Carrito
    Tienda *-- Gestor
    Tienda *-- Facturador
    Catalogo o-- Producto
    Directorio o-- Cliente
    Carrito *-- Item
    Item --> Producto
    Gestor o-- Pedido
    Pedido --> Cliente
    Gestor --> Notificador
    Notificador <|.. AvisoCorreo
    Notificador <|.. AvisoBodega
    AvisoCorreo *-- bitacora : incrustado
    AvisoBodega *-- bitacora : incrustado
    Facturador o-- Factura
    Facturador ..> MetodoPago : usa
    MetodoPago <|.. Tarjeta
    MetodoPago <|.. Transferencia
    MetodoPago <|.. Efectivo
```

## Decisiones de diseño

### Entidades (structs) y por qué
- **`Producto`, `Cliente`, `Pedido`, `Factura`** son las entidades del negocio. Cada una tiene un **constructor** (`NuevoProducto`, `NuevoCliente`, …) que valida todo, para que nunca exista un objeto en estado inválido.
- **Colecciones** (`Catalogo`, `Directorio`, `Gestor`, `Facturador`, `Inventario`) guardan las entidades y aplican las reglas que involucran a varias (sku repetido, transición de estados, numeración de facturas).
- **`Item` (carrito) y `Linea` (pedido) son distintos a propósito:** `Item` apunta al producto (usa el precio vigente mientras se compra); `Linea` **copia** nombre y precio (un pedido confirmado no debe cambiar si mañana sube el precio).
- **`Tienda`** compone todos los módulos y coordina la compra, así `main.go` queda solo con el menú.

### Receptores
- **Getters con receptor por valor** (`func (p Producto) Precio()`): solo leen.
- **Setters y operaciones con receptor puntero** (`func (p *Producto) SetPrecio()`): modifican el original y **validan antes de asignar**.

### Slices y maps
| Dónde | Tipo | Por qué |
|---|---|---|
| `Catalogo.productos`, `Directorio.clientes`, `Gestor.pedidos` | `map` | La operación más común es buscar por clave (sku, cédula/RUC, número). |
| `Inventario.existencias` | `map[string]int` | Stock por sku, acceso directo. |
| `pedidos.transiciones` | `map[Estado][]Estado` | Tabla de qué cambios de estado están permitidos. |
| `Carrito.items`, `Pedido.lineas` | `slice` | Importa el orden en que se agregan. |
| `Facturador.facturas` | `slice` | La numeración es consecutiva; el orden de emisión importa. |
| `Pedido.historial`, `bitacora.enviados` | `slice` | Registro cronológico (trazabilidad). |

Los métodos que devuelven colecciones entregan **copias** (`Items()`, `Lineas()`, `ListarFacturas()`), para que nadie modifique el estado interno desde fuera.

### Encapsulación (Unidad 3)
- **Todos los campos de las entidades son privados** (minúscula). Desde otro paquete solo se leen con getters y se cambian con métodos que validan.
- Ejemplos: no se puede poner un precio de `-100` (`SetPrecio` lo rechaza), no se puede sumar stock negativo, no se puede cambiar un nombre a `"123"`, y la identificación de un cliente no tiene setter porque es la clave de sus facturas.
- Una factura emitida no se edita, solo se anula (como en el SRI).

### Manejo de errores (Unidad 3)
- Toda función que puede fallar devuelve `error` y quien la llama lo revisa; no se ignoran errores.
- **Errores centinela** (`ErrProductoNoExiste`, `ErrClienteNoExiste`, `ErrPagoRechazado`, …) que se reconocen con `errors.Is`.
- **Errores personalizados** con datos: `validacion.ErrorCampo` (qué campo y por qué), `inventario.ErrStockInsuficiente` (disponible vs. solicitado), `pedidos.ErrTransicionInvalida` (de qué estado a cuál). Se leen con `errors.As`.
- Los errores se **envuelven** con `fmt.Errorf("...: %w", err)` para añadir contexto sin perder el original.
- `main.mostrarError` centraliza el manejo: cada tipo de error recibe un mensaje claro.
- Si el pago falla, la compra no queda a medias: el pedido se cancela y no se descuenta stock ni se consume número de factura.

### Interfaces y polimorfismo (Unidad 3)
- **`facturacion.MetodoPago`** con 3 implementaciones: `Tarjeta`, `Transferencia`, `Efectivo`. `Facturador.GenerarFactura` recibe la interfaz y llama a `Cobrar` sin saber el tipo; cada una cobra a su manera (cupo, referencia, cambio).
- **`pedidos.Notificador`** con 2 implementaciones: `AvisoCorreo` (avisa al cliente siempre) y `AvisoBodega` (solo cuando hay que despachar o se cancela). El `Gestor` recorre un `[]Notificador` en cada cambio de estado.
- **Incrustación (embedding):** `AvisoCorreo` y `AvisoBodega` incrustan `bitacora`, así comparten `Enviados()` y `Silenciar()` sin repetir código.
- **Comprobación en tiempo de compilación:** `var _ MetodoPago = (*Tarjeta)(nil)`; si alguien cambia un método, el programa no compila.
- **Aserción de tipo:** en `main.mostrarAvisos` se pregunta `n.(conHistorial)` para saber si un notificador puede listar sus mensajes.
- `Producto`, `Cliente`, `Pedido` y `Factura` implementan `fmt.Stringer` (método `String()`).

### Seguridad (relación con la carrera)
- Validación de toda entrada en un solo paquete (`validacion`): cédula/RUC con código de provincia, correo con `net/mail` y dominio completo, cantidades y precios con límites.
- La tarjeta se valida con el **algoritmo de Luhn** y solo se guardan los **últimos 4 dígitos** (principio de PCI DSS).
- Cada pedido guarda un **historial** de cambios con fecha (trazabilidad).

## Fuentes, posición y conclusiones

**Fuentes consultadas y cómo se aplicaron (con criterio propio):**
- *Effective Go* (The Go Authors): recomienda devolver `error` como último valor y no usar excepciones; se adoptó, pero se fue más allá de comparar textos de error: se crearon tipos propios (`ErrStockInsuficiente`, `ErrTransicionInvalida`) para que el menú pueda leer los datos del fallo con `errors.As`.
- *Go Proverbs* (Rob Pike): "cuanto más grande la interfaz, más débil la abstracción". Por eso `MetodoPago` y `Notificador` tienen solo 2 métodos cada una, y no se creó una interfaz por cada struct (el docente también pidió no agregar interfaces "porque sí").
- *OWASP Top 10* y *OWASP Input Validation Cheat Sheet*: toda entrada es no confiable; de ahí el paquete `validacion`. Se cuestionó la validación de correo de la biblioteca estándar (`net/mail` acepta `ana@correo`), y se agregó la regla del dominio completo.
- *PCI DSS* (PCI Security Standards Council): no almacenar el número completo de tarjeta; se guardan solo los últimos 4 dígitos y se valida con el algoritmo de Luhn.
- Clases de POO de Carlos Arévalo Torres (2026): structs con constructores, receptores puntero/valor, slices y maps justificados, interfaces con 2+ implementaciones.

**Posición del autor:** en Go la POO no se hace con herencia sino con **composición e interfaces pequeñas**. Se eligió composición (`Tienda` contiene los módulos, los notificadores incrustan `bitacora`) en lugar de imitar la herencia de Java. **Límites reconocidos:** los datos viven en memoria (se pierden al cerrar), el cobro y los correos son simulados, no hay usuarios ni roles, y el `Gestor` no es seguro para uso concurrente todavía (se resolverá con `sync.Mutex` en la entrega final).

**Conclusiones y logros (por prioridad):**
1. **Integridad de los datos:** con campos privados y setters que validan, ningún objeto puede quedar en estado inválido (precio negativo, stock negativo, nombre "123").
2. **Compras atómicas:** si el pago falla, el pedido se cancela y no se descuenta stock ni se consume número de factura.
3. **Extensibilidad:** agregar un medio de pago nuevo (por ejemplo, PayPal) solo requiere un tipo con `Cobrar` y `Nombre`; no se toca la facturación.
4. **Trazabilidad:** cada pedido guarda su historial de cambios, base para la auditoría que pide la ciberseguridad.

## De la etapa 1 a la etapa 2

Las 33 funciones planificadas en el Autónomo 1 siguen existiendo, ahora como **métodos** de su estructura:

| Etapa 1 (función suelta) | Etapa 2 (método) |
|---|---|
| `catalogo.AgregarProducto(...)` | `(*Catalogo).AgregarProducto(...)` → usa `NuevoProducto` |
| `catalogo.ActualizarPrecio(sku, p)` *(solo imprimía)* | `(*Catalogo).ActualizarPrecio` → `(*Producto).SetPrecio` (cambia de verdad y valida) |
| `inventario.RegistrarSalida(sku, n)` | `(*Inventario).RegistrarSalida` → devuelve `*ErrStockInsuficiente` |
| `clientes.RegistrarCliente(...)` | `(*Directorio).RegistrarCliente` → usa `NuevoCliente` |
| `carrito.AgregarItem(sku, n)` | `(*Carrito).AgregarItem(*Producto, n)` |
| `pedidos.CambiarEstado(n, texto)` *(aceptaba cualquier texto)* | `(*Gestor).CambiarEstado(n, Estado)` → valida la transición y notifica |
| `pedidos.ListarPedidosCliente(id)` *(devolvía fijo)* | filtra los pedidos reales del cliente |
| `facturacion.GenerarFactura(n, subtotal)` | `(*Facturador).GenerarFactura(n, subtotal, MetodoPago)` |
| `reportes.VentasDelMes(...)` *(devolvía 0)* | `(*Generador).VentasDelMes` → suma facturas vigentes |

**Pendiente para la entrega final:** servicios web (API HTTP), concurrencia (`sync.Mutex`) y pruebas automatizadas.

## Paquetes utilizados
Solo la biblioteca estándar de Go: `fmt`, `errors`, `strings`, `strconv`, `bufio`, `os`, `sort`, `time`, `math`, `net/mail`. No se usan paquetes de terceros.

## Autor
César Andrés Chari Guamán – Universidad Internacional del Ecuador, paralelo 1-CIB-3A.
