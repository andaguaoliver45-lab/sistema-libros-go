package libros

import (
	"errors"
	"strings"
)

var (
	ErrYaPrestado   = errors.New("el libro ya está prestado")
	ErrYaDisponible = errors.New("el libro ya está disponible")
)

// MarcarPrestado muta el libro: pasa a no disponible.
func (l *Libro) MarcarPrestado() error {
	if !l.disponible {
		return ErrYaPrestado
	}
	l.disponible = false
	return nil
}

// MarcarDisponible muta el libro: pasa a disponible.
func (l *Libro) MarcarDisponible() error {
	if l.disponible {
		return ErrYaDisponible
	}
	l.disponible = true
	return nil
}

// Actualizar cambia los datos editables. No toca ID ni disponibilidad.
func (l *Libro) Actualizar(titulo, autor, genero string, paginas int) error {
	titulo = strings.TrimSpace(titulo)
	if titulo == "" {
		return ErrTituloVacio
	}
	if paginas <= 0 {
		return ErrPaginasInvalidas
	}
	l.titulo = titulo
	l.autor = strings.TrimSpace(autor)
	l.genero = strings.TrimSpace(genero)
	l.paginas = paginas
	return nil
}
