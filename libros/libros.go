// Paquete libros: catálogo de libros electrónicos.
package libros

import (
	"errors"
	"fmt"

	"biblioteca/funcional"
)

// Errores del paquete. Se comparan con errors.Is desde afuera.
var (
	ErrIDInvalido       = errors.New("el id debe ser mayor a 0")
	ErrTituloVacio      = errors.New("el título no puede estar vacío")
	ErrPaginasInvalidas = errors.New("las páginas deben ser mayores a 0")
	ErrNoEncontrado     = errors.New("libro no encontrado")
)

// Libro tiene campos privados (encapsulación): desde otros paquetes
// solo se puede leer con los getters y se crea con Nuevo.
type Libro struct {
	id         int
	titulo     string
	autor      string
	genero     string
	paginas    int
	disponible bool
}

// Nuevo es el constructor: valida los datos antes de crear el libro.
func Nuevo(id int, titulo, autor, genero string, paginas int, disponible bool) (Libro, error) {
	if id <= 0 {
		return Libro{}, ErrIDInvalido
	}
	if titulo == "" {
		return Libro{}, ErrTituloVacio
	}
	if paginas <= 0 {
		return Libro{}, ErrPaginasInvalidas
	}
	return Libro{id, titulo, autor, genero, paginas, disponible}, nil
}

// Getters
func (l Libro) ID() int          { return l.id }
func (l Libro) Titulo() string   { return l.titulo }
func (l Libro) Autor() string    { return l.autor }
func (l Libro) Genero() string   { return l.genero }
func (l Libro) Paginas() int     { return l.paginas }
func (l Libro) Disponible() bool { return l.disponible }

// CatalogoInicial devuelve los libros de ejemplo de la biblioteca.
// Los datos son válidos, por eso se arma directo sin pasar por Nuevo.
func CatalogoInicial() []Libro {
	return []Libro{
		{1, "Huasipungo", "Jorge Icaza", "novela", 220, true},
		{2, "Cien años de soledad", "Gabriel García Márquez", "novela", 470, true},
		{3, "El principito", "Antoine de Saint-Exupéry", "infantil", 96, true},
		{4, "1984", "George Orwell", "ciencia ficcion", 328, false},
	}
}

// Buscar devuelve el libro, o ErrNoEncontrado envuelto con el id buscado.
func Buscar(lista []Libro, id int) (Libro, error) {
	for _, l := range lista {
		if l.id == id {
			return l, nil
		}
	}
	return Libro{}, fmt.Errorf("id %d: %w", id, ErrNoEncontrado)
}

// Disponibles devuelve solo los libros que se pueden prestar.
func Disponibles(lista []Libro) []Libro {
	return funcional.Filter(lista, func(l Libro) bool { return l.disponible })
}

// PorGenero devuelve los libros de un género específico.
func PorGenero(lista []Libro, genero string) []Libro {
	return funcional.Filter(lista, func(l Libro) bool { return l.genero == genero })
}

// CambiarDisponibilidad devuelve un NUEVO catálogo con el libro actualizado.
// Map recibe una copia de cada libro, así el catálogo original no se modifica.
func CambiarDisponibilidad(lista []Libro, id int, disponible bool) []Libro {
	return funcional.Map(lista, func(l Libro) Libro {
		if l.id == id {
			l.disponible = disponible
		}
		return l
	})
}

// Titulos transforma la lista de libros en una lista de títulos.
func Titulos(lista []Libro) []string {
	return funcional.Map(lista, func(l Libro) string { return l.titulo })
}
