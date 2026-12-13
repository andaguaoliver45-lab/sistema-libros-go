# Biblioteca Digital en Go

Sistema de gestión de una biblioteca digital con **servicios web en JSON**, **programación orientada a objetos** y **concurrencia** en la gestión de solicitudes. Proyecto final de Programación Orientada a Objetos.

## Datos del grupo

| Campo | Detalle |
|---|---|
| Materia | Programación Orientada a Objetos |
| Paralelo | 1-CIB-3A |
| Docente | Carlos Andrés Arévalo Torres |
| Integrante | Oliver Alexander Andagua Chuquitarco |
| Universidad | Universidad Internacional del Ecuador (UIDE) |
| Fecha | 13 de diciembre de 2026 |

## Objetivo

Construir una API REST en Go que administre un catálogo de libros y sus préstamos, aplicando POO (encapsulación y métodos con receptor puntero que mutan el estado), manejo de errores propio y concurrencia segura cuando varias solicitudes llegan al mismo tiempo.

## Funcionalidades

- CRUD completo de libros (crear, consultar, actualizar, eliminar).
- Filtros por género y por disponibilidad.
- Préstamo y devolución de libros con validaciones.
- Cálculo de multas por retraso (closure).
- Reporte resumen del sistema.
- Concurrencia: si varias solicitudes piden prestar el mismo libro a la vez, solo una gana y el resto recibe `409 Conflict`.

## Servicios web (8 endpoints)

| # | Método | Ruta | Descripción | Códigos |
|---|---|---|---|---|
| 1 | GET | `/libros` | Lista libros (`?genero=` y `?disponible=true`) | 200 |
| 2 | GET | `/libros/{id}` | Obtiene un libro | 200, 400, 404 |
| 3 | POST | `/libros` | Crea un libro | 201, 400 |
| 4 | PUT | `/libros/{id}` | Actualiza un libro | 200, 400, 404 |
| 5 | DELETE | `/libros/{id}` | Elimina un libro | 204, 404 |
| 6 | POST | `/prestamos` | Presta un libro | 201, 400, 404, 409 |
| 7 | POST | `/prestamos/{id}/devolver` | Devuelve un préstamo | 200, 404, 409 |
| 8 | GET | `/reportes` | Resumen del sistema | 200 |

Ejemplo de cuerpo para crear un libro:

```json
{"titulo": "Pedro Páramo", "autor": "Juan Rulfo", "genero": "novela", "paginas": 128}
```

Ejemplo de cuerpo para prestar:

```json
{"libro_id": 1, "usuario": "oliver", "dias": 7}
```

## Arquitectura

```
biblioteca/
├── funcional/        Filter y Map genéricos
├── libros/           Libro (campos privados, getters, métodos con receptor puntero)
├── prestamos/        Prestamo, interfaz Prestable, Multa
├── lectura/          Lectura de datos
├── reportes/         Reportes sobre préstamos
├── api/              Almacen (RWMutex), servidor HTTP, DTOs JSON y pruebas
├── cmd/servidor/     Punto de entrada del servidor (:8080)
└── main.go           Demo por consola
```

### Programación orientada a objetos

- **Encapsulación:** `Libro` y `Prestamo` tienen campos privados; se crean con constructores que validan.
- **Métodos con receptor puntero** que mutan el estado: `Libro.MarcarPrestado()`, `Libro.MarcarDisponible()`, `Libro.Actualizar(...)` y `Prestamo.Devolver()`.
- **Interfaz `Prestable`:** la cumplen dos tipos, `libros.Libro` y el tipo `libroFalso` de las pruebas.
- **Errores propios** comparados con `errors.Is` y traducidos a códigos HTTP.

### Concurrencia

El `Almacen` protege el catálogo y los préstamos con `sync.RWMutex`: lecturas con `RLock` (muchos a la vez) y escrituras con `Lock`. Revisar la disponibilidad y marcar el libro como prestado ocurre dentro del mismo `Lock`, y `Catalogo()` devuelve una copia del slice para evitar condiciones de carrera.

## Cómo ejecutar

Requisitos: Go 1.27.3 y Git.

```bash
git clone https://github.com/andaguaoliver45-lab/sistema-libros-go.git
cd sistema-libros-go
go run ./cmd/servidor
```

El servidor queda escuchando en `http://localhost:8080`. Prueba con curl:

```bash
curl -i localhost:8080/libros
curl -i -X POST localhost:8080/prestamos \
  -H "Content-Type: application/json" \
  -d '{"libro_id":1,"usuario":"oliver","dias":7}'
```

## Pruebas

```bash
go test -race ./...
```

| Tipo | Dónde | Qué comprueba |
|---|---|---|
| Unitarias | `libros/`, `prestamos/` | Constructores, validaciones, mutaciones, multas |
| Integración | `api/api_test.go` | Los 8 endpoints con `httptest`, incluidos los errores 400, 404 y 409 |
| Aceptación | `api/aceptacion_test.go` | Crear libro → prestar → devolver → eliminar, con reporte en cada paso |
| Concurrencia | `api/concurrencia_test.go` | 50 goroutines prestando el mismo libro: solo una gana |

### Errores encontrados durante el desarrollo

| Error | Causa | Solución |
|---|---|---|
| `expected 'package', found 'EOF'` | Archivo vacío al moverlo | Volver a pegar el contenido y guardar |
| Archivos dentro de una subcarpeta `libros/libros/` | Carpeta creada de más | Mover los archivos al paquete correcto |
| `Devolver` duplicada | Se pegó la función de copia en lugar del método | Usar el método con receptor puntero |
| `undefined: itoa` | Faltaba la función auxiliar en la prueba | Definirla con `strconv.Itoa` |
| `ErrYaPrestado` daba 400 | El error nuevo no estaba en `codigoHTTP` | Agregarlo al caso 409 |

## Estado del proyecto

Servicios web, POO, concurrencia y pruebas completos. Pendientes de la entrega: informe, presentación y video demo.