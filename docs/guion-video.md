---
title: "Guion del video demostrativo – Tecniforze Store (entrega final POO)"
author: "César Andrés Chari Guamán · 1-CIB-3A · Docente: Carlos Arévalo Torres"
date: "13 de diciembre de 2026"
---

**Duración objetivo:** 7 a 9 minutos. **Cámara encendida** (el docente califica lenguaje no verbal): rostro visible en una esquina mientras compartes pantalla. Habla con tus palabras; no leas. Este guion es una guía, no un texto para recitar.

**Antes de grabar (2 min):**

1. En la carpeta del repo: `git pull` y `git checkout entrega-final` (o `main` si ya aprobaste el PR).
2. Terminal 1: `go run . -web` (déjala visible a la izquierda: ahí salen los logs y los avisos).
3. Terminal 2: tenla lista para `go test -race -v ./api` y `bash docs/demo.sh`.
4. Abre la presentación y el README en GitHub en otra pestaña.

| Min. | Qué muestras | Qué dices (idea, con tus palabras) |
|------|------------|-------------------------------------------|
| 0:00–0:40 | Cámara + diapositiva 1 y 2 | Quién eres, qué es Tecniforze (negocio real de tu familia, equipos Ricoh en Guayaquil) y **por qué elegiste el tema**: el riesgo de vender dos veces el último repuesto. Creativo, enfocado, factible. |
| 0:40–1:30 | Diapositivas 3 y 4 | El objetivo y cómo creció en 8 semanas: U1 paquetes → U2 structs/slices/maps → U3 encapsulación, errores, interfaces → U4 web, JSON, concurrencia. El menú y la API usan la misma `Tienda`. |
| 1:30–2:30 | VS Code: `api/servidor.go` | `Servidor` es un **struct con métodos** (no funciones sueltas) y cumple la interfaz `http.Handler`. Señala el `sync.Mutex` y lee el comentario del **porqué** (cada solicitud es una goroutine; un solo candado para evitar deadlock). Muestra `fallar()`: `errors.Is/As` → 400/402/404/409. |
| 2:30–3:00 | `api/dto.go` | Por qué hay DTO: los campos son privados (encapsulación) y `encoding/json` no los ve; no se rompió la encapsulación. `ConstruirMetodo` devuelve la **interfaz** `MetodoPago`. |
| 3:00–5:30 | Terminal 2: `bash docs/demo.sh` | Ve paso a paso (Enter). Comenta en voz alta: crear producto (201), **precio negativo rechazado (400)** por el setter que valida, cliente con cédula validada, **compra con tarjeta** (señala en la terminal 1 los avisos al correo y a bodega = polimorfismo de `Notificador`), compra sin stock (409), transición inválida (409), cancelar devuelve stock y anula factura, resumen del mes. |
| 5:30–6:15 | Paso 18 del demo | **Concurrencia en vivo:** 30 compras simultáneas del mismo fusor. Solo se venden las que hay en stock (201) y el resto recibe 409; el stock termina en 0, nunca negativo. Explica qué pasaría sin el Mutex. |
| 6:15–7:00 | Terminal 2: `go test -race -v ./api` | 40 casos pasan, incluida la prueba de 50 goroutines con `sync.WaitGroup`. `-race` es el detector de carreras de Go: no encuentra ninguna. |
| 7:00–8:00 | Diapositivas 10 y 11 | **Visualización del futuro**: en 2027 la copiadora llama sola a `POST /api/pedidos` cuando le falta tóner; IA que predice demanda; pagos y SRI por la misma interfaz; Zero Trust. Limitaciones honestas: memoria, un solo Mutex, sin autenticación, y qué harías. |
| 8:00–8:45 | Cámara + diapositivas 12 y 13 | Tu **postura**: "un servicio web es tan confiable como los objetos que expone". Pros y contras. Qué aprendiste, qué fue difícil (pasar de funciones a métodos, probar la concurrencia) y dónde lo aplicarás. Cierra mirando a la cámara. |

**Frases clave para la rúbrica** (dilas en algún momento):

- *Toma de decisiones:* "Decidí usar un solo Mutex y no uno por módulo porque…", "Decidí que la compra sea una sola solicitud porque…", "Decidí no usar paquetes de terceros porque…".
- *Argumento principal:* "A favor… en contra… por eso mi postura es…".
- *Implicaciones:* "La misma condición de carrera en un banco duplicaría una transferencia (CWE-362)".

**Entrega en Canvas:** enlace del repositorio, la presentación (PPTX o PDF) y el enlace del video (YouTube no listado o Drive con acceso público).
