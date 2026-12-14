# Tecniforze Store

Sistema de gestión de e-commerce para la venta de equipos copiadores Ricoh, suministros y repuestos, expuesto como **servicios web REST con JSON** y como menú de consola.

| | |
|---|---|
| **Universidad** | Universidad Internacional del Ecuador (UIDE) – Ingeniería en Ciberseguridad |
| **Asignatura** | Programación Orientada a Objetos – paralelo 1-CIB-3A |
| **Docente** | Carlos Andrés Arévalo Torres |
| **Autor (trabajo individual)** | César Andrés Chari Guamán |
| **Entrega** | Proyecto final integrador (Evaluación en contacto con el docente) – 13 de diciembre de 2026 |
| **Lenguaje** | Go 1.22+ (solo biblioteca estándar) |

## Objetivo del programa

Digitalizar la venta de una distribuidora pequeña de equipos Ricoh en Guayaquil (Grupo Tecniforze): que catálogo, inventario, clientes, pedidos y facturación estén en un solo sistema, con **datos que no pueden quedar inválidos**, **compras que no se quedan a medias** y un **servicio web seguro ante muchos clientes simultáneos** (no se vende dos veces el último repuesto). Es un tema acotado y real: la empresa existe y hoy lleva estos procesos en hojas de cálculo y WhatsApp.

## Cómo ejecutarlo

```bash
go build ./...          # compila todos los paquetes
go vet ./...            # revisión estática
go test ./...           # 5 pruebas con 40 casos (servicios web + concurrencia)
go test -race ./...     # las mismas pruebas con el detector de carreras de Go
go run .                # menú de consola (opción 9 inicia la API)
go run . -web           # servicios web en http://localhost:8080/api
bash docs/demo.sh       # (en otra terminal) recorrido guiado de los 14 servicios con curl
```

Tarjeta de prueba (pasa la validación de Luhn): `4111 1111 1111 1111`.

## Presentación y video

- Presentación: [`docs/Presentacion_Final_POO_Tecniforze_Chari.pdf`](docs/Presentacion_Final_POO_Tecniforze_Chari.pdf) (también en `.pptx`): introducción y criterio de selección, aplicaciones prácticas, **visualización del futuro (Tecniforze 2030)**, limitaciones y conclusión reflexiva.
- Guion del video demostrativo: [`docs/guion-video.md`](docs/guion-video.md).

## Principales funcionalidades

1. **Catálogo**: listar (con filtro por categoría), consultar, crear productos y cambiar precios con validación.
2. **Inventario**: stock por producto, entradas de mercadería, alerta de productos bajo el mínimo.
3. **Clientes**: registro con validación de cédula (10) o RUC (13) y correo; tipo persona/empresa.
4. **Compra completa en una sola llamada**: valida stock, crea el pedido, cobra con **tarjeta, transferencia o efectivo** (polimorfismo), emite factura con IVA 15 % y descuenta inventario. Si el pago falla, nada queda a medias.
5. **Pedidos**: estados `pendiente → pagado → enviado → entregado` con transiciones validadas, historial con fecha y avisos automáticos por correo y a bodega (polimorfismo con `Notificador`).
6. **Cancelación**: si el pedido estaba pagado, devuelve el stock y anula la factura.
7. **Reportes**: ventas del mes, productos más vendidos, clientes frecuentes.
8. **Concurrencia segura**: cada solicitud HTTP corre en su goroutine; un `sync.Mutex` protege los datos.

## Servicios web (Unidad 4)

Todos reciben y devuelven **JSON** (`encoding/json`), con `Content-Type: application/json`. Los errores siempre tienen la forma `{"error": "...", "campo": "...", "codigo": 400}`.

| # | Método y ruta | Qué hace | Éxito | Errores |
|---|---|---|---|---|
| 1 | `GET /api/salud` | Estado del servicio | 200 | – |
| 2 | `GET /api/productos?categoria=` | Catálogo con stock, filtro opcional | 200 | 400 categoría inválida |
| 3 | `GET /api/productos/{sku}` | Un producto con su stock | 200 | 404 |
| 4 | `POST /api/productos` | Crea producto y stock inicial | 201 | 400 dato inválido, 409 sku duplicado |
| 5 | `PUT /api/productos/{sku}/precio` | Cambia el precio (setter que valida) | 200 | 400, 404 |
| 6 | `POST /api/inventario/{sku}/entradas` | Registra mercadería que llega | 200 | 400, 404 |
| 7 | `GET /api/clientes` | Lista clientes | 200 | – |
| 8 | `POST /api/clientes` | Registra cliente (cédula/RUC, correo) | 201 | 400, 409 duplicado |
| 9 | `POST /api/pedidos` | **Compra completa**: pedido + cobro + factura + stock | 201 | 400, 402 pago rechazado, 404, 409 sin stock |
| 10 | `GET /api/pedidos?estado=&cliente=` | Lista pedidos con filtros | 200 | 400 estado inválido |
| 11 | `GET /api/pedidos/{numero}` | Pedido con líneas e historial | 200 | 400, 404 |
| 12 | `PUT /api/pedidos/{numero}/estado` | Avanza el estado y notifica | 200 | 400, 404, 409 transición inválida |
| 13 | `DELETE /api/pedidos/{numero}` | Cancela; devuelve stock y anula factura | 200 | 404, 409 ya enviado |
| 14 | `GET /api/facturas` | Facturas emitidas (y anuladas) | 200 | – |
| 15 | `GET /api/reportes/resumen` | Ventas del mes, top productos y clientes, bajo mínimo | 200 | – |

Ejemplo de compra:

```bash
curl -X POST localhost:8080/api/pedidos -d '{
  "cliente": "0912345678",
  "items": [{"sku": "SU-010", "cantidad": 2}],
  "pago": {"tipo": "transferencia", "banco": "Banco Guayaquil", "referencia": "778899"}
}'
```

Respuesta (resumida): `{"pedido": {"numero": 1003, "estado": "pagado", ...}, "factura": {"numero": "001-001-000000003", "subtotal": 125, "iva": 18.75, "total": 143.75}, "metodo_pago": "Transferencia Banco Guayaquil"}`.

### Decisiones de diseño de la API
- **Paquete `api` separado:** solo traduce HTTP ⇄ objetos. Las reglas siguen en `tienda` y en cada módulo, así el menú y la API usan la misma lógica (no se duplicó nada).
- **`api.Servidor` es un struct con métodos** (cada servicio es un método), no funciones sueltas. Implementa la interfaz `http.Handler` (`ServeHTTP`), por eso `http.ListenAndServe` lo acepta: polimorfismo de la biblioteca estándar.
- **DTO con etiquetas `json`** (`api/dto.go`): las entidades tienen campos privados y `encoding/json` no los ve. En lugar de romper la encapsulación, cada entidad se copia a un DTO de solo lectura.
- **Enrutador de Go 1.22** (`"POST /api/pedidos"`, `{sku}` con `r.PathValue`): sin paquetes de terceros; un método no registrado responde 405 automáticamente.
- **Errores → códigos HTTP en un solo método** (`Servidor.fallar`) con `errors.Is`/`errors.As`: 400 dato inválido, 402 pago rechazado, 404 no existe, 409 conflicto (stock, estado, duplicado).
- **Seguridad de entrada:** `DisallowUnknownFields` rechaza campos inesperados, `MaxBytesReader` limita el cuerpo a 1 MB y toda la validación de negocio (cédula, correo, precio, Luhn) se reutiliza.
- **La compra va en una sola solicitud** (`Tienda.ComprarDirecto`): en HTTP cada solicitud es independiente; armar un carrito compartido entre clientes sería inseguro.

## Concurrencia (Unidad 4)

`net/http` atiende **cada solicitud en su propia goroutine**. Sin protección, dos compras simultáneas del último repuesto leerían "stock = 1" y venderían dos veces; además, Go detiene el programa si dos goroutines escriben un `map` a la vez.

- `api.Servidor` tiene un **`sync.Mutex`**. Cada servicio hace `s.mu.Lock()` y `defer s.mu.Unlock()` alrededor de la parte que toca la tienda (sección crítica). El `defer` garantiza que se libere aunque haya un `return` por error.
- **Un solo candado y no uno por módulo:** una compra toca catálogo, inventario, pedidos y facturas a la vez; con varios candados podría haber interbloqueo (deadlock). Las operaciones duran microsegundos, así que la espera es imperceptible.
- La lectura del JSON y la validación se hacen **antes** de tomar el candado, para que la sección crítica sea lo más corta posible.
- **Evidencia:** la prueba `TestComprasConcurrentesNoSobrevenden` lanza 50 goroutines (con `sync.WaitGroup`) que compran a la vez 1 unidad de un repuesto con stock 2: siempre hay exactamente 2 ventas (201) y 48 rechazos (409), y `go test -race` no detecta carreras. El paso 18 de `docs/demo.sh` repite el experimento con 30 `curl` en paralelo.

## Pruebas (Unidad 4)

`api/servidor_test.go` usa `testing` y `net/http/httptest` (se llama al servidor en memoria, sin abrir puertos):

| Prueba | Qué comprueba |
|---|---|
| `TestServiciosCodigosHTTP` | 36 casos en tabla: cada servicio con su caso de éxito y sus errores (JSON mal formado, campo desconocido, precio negativo, cliente duplicado, sin stock, pago rechazado, transición inválida, 405…) |
| `TestCompraCompletaJSON` | Compra con tarjeta: estado pagado, total con IVA, stock descontado; al cancelar el stock vuelve |
| `TestCompraFallidaNoContamina` | Un pago rechazado no deja productos en el carrito para la siguiente compra |
| `TestComprasConcurrentesNoSobrevenden` | 50 compras simultáneas: no se vende más de lo que hay |
| `TestLecturasYEscriturasEnParalelo` | Lecturas y escrituras mezcladas en paralelo sin carreras (`-race`) |

## Integración de las 4 unidades

| Unidad | Temas | Dónde está en el código |
|---|---|---|
| 1 | Paquetes, funciones, tipos, módulo Go | 11 paquetes con responsabilidad única (`catalogo`, `inventario`, …, `api`); `go.mod` |
| 2 | Structs, métodos, receptores, slices, maps | Entidades con constructores; receptores valor (lectura) vs. puntero (cambio); maps para búsqueda por clave, slices donde importa el orden (ver tabla más abajo) |
| 3 | Encapsulación, errores, interfaces | Campos privados + setters que validan; errores centinela y personalizados (`errors.Is/As`, `%w`); `MetodoPago` (3 impl.) y `Notificador` (2 impl.) usadas polimórficamente |
| 4 | Servicios web, JSON, concurrencia, pruebas | Paquete `api` con 15 servicios REST, DTO JSON, `sync.Mutex`, goroutines y `WaitGroup` en pruebas, `httptest` |

## Cronograma del proyecto (semanas 1 a 8)

| Semana | Unidad / tema | Avance del proyecto |
|---|---|---|
| S1–S2 | U1: Temas 1 y 2 | Autónomo 1: selección del sistema (e-commerce Ricoh), objetivo, 7 paquetes y 33 funciones planificadas |
| S3–S4 | U2: Temas 3 y 4 | Structs, métodos, slices y maps; las funciones pasan a métodos |
| S5–S6 | U3: Temas 5 y 6 | Autónomo 2: encapsulación, manejo de errores, interfaces y polimorfismo, menú de consola |
| S7–S8 | U4: Temas 7 y 8 | Entrega final: servicios web JSON, concurrencia con `sync.Mutex`, pruebas automatizadas, presentación y video |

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
| `tienda` | Une los módulos y coordina la compra | `Tienda`, `LineaCompra` |
| `api` *(entrega final)* | Servicios web REST con JSON y concurrencia | `Servidor` (con `sync.Mutex`), DTO `*JSON`, `Solicitud*` |

`main.go` solo arranca el programa: `-web` inicia la API; sin opciones muestra el menú.

## Diagrama de clases

```mermaid
classDiagram
    direction LR
    class Servidor {
        -mu sync.Mutex
        -tienda Tienda
        -rutas ServeMux
        +ServeHTTP(w, r)
        -crearPedido(w, r)
        -fallar(w, error)
    }
    class Handler {
        <<interface http>>
        +ServeHTTP(w, r)
    }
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

    Handler <|.. Servidor
    Servidor --> Tienda : protege con Mutex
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

**Posición del autor:** en Go la POO no se hace con herencia sino con **composición e interfaces pequeñas**. Se eligió composición (`Tienda` contiene los módulos, los notificadores incrustan `bitacora`) en lugar de imitar la herencia de Java. **Límites reconocidos:** los datos viven en memoria (se pierden al cerrar), el cobro y los correos son simulados, no hay usuarios ni roles, y la concurrencia se resolvió con un único `sync.Mutex` en la API (ver "Limitaciones e implicaciones").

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

**Entrega final:** lo pendiente (servicios web, concurrencia con `sync.Mutex` y pruebas automatizadas) quedó implementado en el paquete `api`.

## Limitaciones e implicaciones

| Limitación | Implicación | Mejora propuesta |
|---|---|---|
| Datos en memoria | Al reiniciar se pierde todo | Base de datos (PostgreSQL) detrás de las mismas estructuras |
| Un solo `sync.Mutex` | Las lecturas también esperan; con miles de usuarios sería un cuello de botella | `sync.RWMutex` (lecturas en paralelo) o un candado por módulo con orden fijo |
| Sin autenticación | Cualquiera puede crear productos o cancelar pedidos | Tokens JWT y roles (vendedor, bodega, cliente), HTTPS |
| Pago y correo simulados | No hay cobro real ni facturación electrónica del SRI | Integrar pasarela de pago y el web service del SRI |
| Sin límite de solicitudes | Vulnerable a abuso (fuerza bruta, DoS) | *Rate limiting* y registro de auditoría |

**Implicación para la carrera:** el mismo error que en una tienda vende dos veces un repuesto, en un banco duplica una transferencia. Las condiciones de carrera son una clase de vulnerabilidad (CWE-362) y la validación de entradas es la primera defensa de OWASP: la POO bien aplicada es también seguridad.

## Paquetes utilizados
Solo la biblioteca estándar de Go: `fmt`, `errors`, `strings`, `strconv`, `bufio`, `os`, `sort`, `time`, `math`, `net/mail`, `flag`, `log`, `net/http`, `encoding/json`, `sync`, `testing`, `net/http/httptest`. No se usan paquetes de terceros (decisión: menos dependencias = menos superficie de ataque en la cadena de suministro).

## Autor
César Andrés Chari Guamán – Universidad Internacional del Ecuador, paralelo 1-CIB-3A.
