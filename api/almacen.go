// Paquete api: servicios web de la biblioteca.
package api

import (
	"errors"
	"slices"
	"sync"

	"biblioteca/funcional"
	"biblioteca/libros"
	"biblioteca/prestamos"
	"biblioteca/reportes"
)

var ErrPrestamoNoEncontrado = errors.New("préstamo no encontrado")

// Almacen guarda el estado compartido. El RWMutex protege el acceso
// cuando varias solicitudes llegan al mismo tiempo (concurrencia).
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

// ---- Lecturas (RLock: muchos lectores a la vez) ----

func (a *Almacen) Catalogo() []libros.Libro {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.catalogo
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
	a.catalogo = append(slices.Clone(a.catalogo), l)
	a.sigLibroID++
	return l, nil
}

func (a *Almacen) ActualizarLibro(id int, titulo, autor, genero string, paginas int) (libros.Libro, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	actual, err := libros.Buscar(a.catalogo, id)
	if err != nil {
		return libros.Libro{}, err
	}
	nuevo, err := libros.Nuevo(id, titulo, autor, genero, paginas, actual.Disponible())
	if err != nil {
		return libros.Libro{}, err
	}
	a.catalogo = funcional.Map(a.catalogo, func(l libros.Libro) libros.Libro {
		if l.ID() == id {
			return nuevo
		}
		return l
	})
	return nuevo, nil
}

func (a *Almacen) EliminarLibro(id int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := libros.Buscar(a.catalogo, id); err != nil {
		return err
	}
	a.catalogo = funcional.Filter(a.catalogo, func(l libros.Libro) bool { return l.ID() != id })
	return nil
}

// Prestar: revisar disponibilidad y marcar el libro como prestado ocurre
// dentro del MISMO Lock, así dos solicitudes simultáneas no pueden
// prestar el mismo libro.
func (a *Almacen) Prestar(libroID int, usuario string, dias int) (prestamos.Prestamo, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	libro, err := libros.Buscar(a.catalogo, libroID)
	if err != nil {
		return prestamos.Prestamo{}, err
	}
	p, err := prestamos.Prestar(a.sigPrestamoID, libro, usuario, dias)
	if err != nil {
		return prestamos.Prestamo{}, err
	}
	a.catalogo = libros.CambiarDisponibilidad(a.catalogo, libroID, false)
	a.registroPrestamos = append(slices.Clone(a.registroPrestamos), p)
	a.sigPrestamoID++
	return p, nil
}

func (a *Almacen) Devolver(prestamoID int) (prestamos.Prestamo, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, p := range a.registroPrestamos {
		if p.ID() != prestamoID {
			continue
		}
		dev, err := prestamos.Devolver(p)
		if err != nil {
			return prestamos.Prestamo{}, err
		}
		nuevos := slices.Clone(a.registroPrestamos)
		nuevos[i] = dev
		a.registroPrestamos = nuevos
		a.catalogo = libros.CambiarDisponibilidad(a.catalogo, p.LibroID(), true)
		return dev, nil
	}
	return prestamos.Prestamo{}, ErrPrestamoNoEncontrado
}
