// Paquete api: servicios web de la biblioteca.
package api

import (
	"errors"
	"slices"
	"sync"

	"biblioteca/libros"
	"biblioteca/prestamos"
	"biblioteca/reportes"
)

var ErrPrestamoNoEncontrado = errors.New("préstamo no encontrado")

// Almacen guarda el estado compartido. El RWMutex protege el acceso
// cuando varias solicitudes llegan al mismo tiempo (concurrencia).
// El catálogo y los préstamos se MUTAN en el lugar con métodos de
// receptor puntero (POO), siempre dentro del Lock.
type Almacen struct {
	mu                sync.RWMutex
	catalogo          []libros.Libro
	registroPrestamos []prestamos.Prestamo
	sigLibroID        int
	sigPrestamoID     int
}

func NuevoAlmacen() *Almacen {
	return &Almacen{
		catalogo:      libros.CatalogoInicial(),
		sigLibroID:    5,
		sigPrestamoID: 1,
	}
}

// indiceLibro devuelve la posición del libro en el catálogo (o error).
// Solo se llama con el mutex ya tomado.
func (a *Almacen) indiceLibro(id int) (int, error) {
	i := slices.IndexFunc(a.catalogo, func(l libros.Libro) bool { return l.ID() == id })
	if i < 0 {
		return -1, libros.ErrNoEncontrado
	}
	return i, nil
}

// ---- Lecturas (RLock: muchos lectores a la vez) ----

// Catalogo devuelve una COPIA del slice. Como Libro guarda solo valores
// (sin punteros), la copia es independiente y no hay carrera de datos.
func (a *Almacen) Catalogo() []libros.Libro {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return slices.Clone(a.catalogo)
}

func (a *Almacen) BuscarLibro(id int) (libros.Libro, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return libros.Buscar(a.catalogo, id)
}

type Resumen struct {
	TotalLibros       int `json:"total_libros"`
	LibrosDisponibles int `json:"libros_disponibles"`
	PrestamosTotales  int `json:"prestamos_totales"`
	PrestamosActivos  int `json:"prestamos_activos"`
}

func (a *Almacen) Resumen() Resumen {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return Resumen{
		TotalLibros:       len(a.catalogo),
		LibrosDisponibles: len(libros.Disponibles(a.catalogo)),
		PrestamosTotales:  len(a.registroPrestamos),
		PrestamosActivos:  len(reportes.Activos(a.registroPrestamos)),
	}
}

// ---- Escrituras (Lock: un solo escritor a la vez) ----

func (a *Almacen) AgregarLibro(titulo, autor, genero string, paginas int) (libros.Libro, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	l, err := libros.Nuevo(a.sigLibroID, titulo, autor, genero, paginas, true)
	if err != nil {
		return libros.Libro{}, err
	}
	a.catalogo = append(a.catalogo, l)
	a.sigLibroID++
	return l, nil
}

func (a *Almacen) ActualizarLibro(id int, titulo, autor, genero string, paginas int) (libros.Libro, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	i, err := a.indiceLibro(id)
	if err != nil {
		return libros.Libro{}, err
	}
	if err := a.catalogo[i].Actualizar(titulo, autor, genero, paginas); err != nil {
		return libros.Libro{}, err
	}
	return a.catalogo[i], nil
}

func (a *Almacen) EliminarLibro(id int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	i, err := a.indiceLibro(id)
	if err != nil {
		return err
	}
	a.catalogo = slices.Delete(a.catalogo, i, i+1)
	return nil
}

// Prestar: revisar disponibilidad y marcar el libro como prestado ocurre
// dentro del MISMO Lock, así dos solicitudes simultáneas no pueden
// prestar el mismo libro.
func (a *Almacen) Prestar(libroID int, usuario string, dias int) (prestamos.Prestamo, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	i, err := a.indiceLibro(libroID)
	if err != nil {
		return prestamos.Prestamo{}, err
	}
	p, err := prestamos.Prestar(a.sigPrestamoID, a.catalogo[i], usuario, dias)
	if err != nil {
		return prestamos.Prestamo{}, err
	}
	if err := a.catalogo[i].MarcarPrestado(); err != nil {
		return prestamos.Prestamo{}, err
	}
	a.registroPrestamos = append(a.registroPrestamos, p)
	a.sigPrestamoID++
	return p, nil
}

func (a *Almacen) Devolver(prestamoID int) (prestamos.Prestamo, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	i := slices.IndexFunc(a.registroPrestamos, func(p prestamos.Prestamo) bool { return p.ID() == prestamoID })
	if i < 0 {
		return prestamos.Prestamo{}, ErrPrestamoNoEncontrado
	}
	if err := a.registroPrestamos[i].Devolver(); err != nil {
		return prestamos.Prestamo{}, err
	}
	// Si el libro ya fue eliminado del catálogo, no hay nada que liberar.
	if j, err := a.indiceLibro(a.registroPrestamos[i].LibroID()); err == nil {
		_ = a.catalogo[j].MarcarDisponible()
	}
	return a.registroPrestamos[i], nil
}
