// Paquete lectura: progreso de lectura del usuario.
package lectura

import (
	"errors"

	"biblioteca/funcional"
)

var (
	ErrLibroSinPaginas  = errors.New("el libro no tiene páginas válidas")
	ErrPaginasNegativas = errors.New("las páginas a avanzar no pueden ser negativas")
)

// Leible es la interfaz que necesita el progreso: título y total de páginas.
// libros.Libro la cumple sin que este paquete lo importe.
type Leible interface {
	Titulo() string
	Paginas() int
}

// Progreso tiene campos privados; se crea con NuevoProgreso.
type Progreso struct {
	libro         Leible
	paginasLeidas int
}

// NuevoProgreso valida que el libro exista y tenga páginas.
func NuevoProgreso(l Leible) (Progreso, error) {
	if l == nil || l.Paginas() <= 0 {
		return Progreso{}, ErrLibroSinPaginas
	}
	return Progreso{libro: l}, nil
}

func (p Progreso) PaginasLeidas() int { return p.paginasLeidas }

// Avanzar devuelve un NUEVO progreso con las páginas sumadas (sin pasar del total).
func Avanzar(p Progreso, paginas int) (Progreso, error) {
	if paginas < 0 {
		return Progreso{}, ErrPaginasNegativas
	}
	p.paginasLeidas += paginas
	if p.paginasLeidas > p.libro.Paginas() {
		p.paginasLeidas = p.libro.Paginas()
	}
	return p, nil
}

// Porcentaje calcula cuánto del libro se ha leído.
func Porcentaje(p Progreso) float64 {
	if p.libro == nil {
		return 0
	}
	return float64(p.paginasLeidas) / float64(p.libro.Paginas()) * 100
}

// TotalPaginasLeidas suma las páginas leídas de todos los libros usando Reduce.
func TotalPaginasLeidas(lista []Progreso) int {
	return funcional.Reduce(lista, 0, func(acc int, p Progreso) int { return acc + p.paginasLeidas })
}
