package libros

import (
	"errors"
	"testing"
)

func TestNuevo(t *testing.T) {
	casos := []struct {
		nombre   string
		id       int
		titulo   string
		paginas  int
		esperado error
	}{
		{"válido", 1, "Huasipungo", 220, nil},
		{"id cero", 0, "Huasipungo", 220, ErrIDInvalido},
		{"id negativo", -5, "Huasipungo", 220, ErrIDInvalido},
		{"título vacío", 1, "", 220, ErrTituloVacio},
		{"páginas cero", 1, "Huasipungo", 0, ErrPaginasInvalidas},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			l, err := Nuevo(c.id, c.titulo, "Jorge Icaza", "novela", c.paginas, true)
			if !errors.Is(err, c.esperado) {
				t.Fatalf("error = %v, esperado %v", err, c.esperado)
			}
			if err == nil && l.ID() != c.id {
				t.Errorf("ID = %d, esperado %d", l.ID(), c.id)
			}
		})
	}
}

func TestMarcarPrestado(t *testing.T) {
	l, _ := Nuevo(1, "Huasipungo", "Jorge Icaza", "novela", 220, true)

	if err := l.MarcarPrestado(); err != nil {
		t.Fatalf("primer préstamo falló: %v", err)
	}
	if l.Disponible() {
		t.Error("después de MarcarPrestado el libro debería estar no disponible")
	}
	if err := l.MarcarPrestado(); !errors.Is(err, ErrYaPrestado) {
		t.Errorf("segundo préstamo: error = %v, esperado ErrYaPrestado", err)
	}
}

func TestMarcarDisponible(t *testing.T) {
	l, _ := Nuevo(4, "1984", "George Orwell", "ciencia ficcion", 328, false)

	if err := l.MarcarDisponible(); err != nil {
		t.Fatalf("MarcarDisponible falló: %v", err)
	}
	if !l.Disponible() {
		t.Error("el libro debería estar disponible")
	}
	if err := l.MarcarDisponible(); !errors.Is(err, ErrYaDisponible) {
		t.Errorf("segunda vez: error = %v, esperado ErrYaDisponible", err)
	}
}

func TestActualizar(t *testing.T) {
	l, _ := Nuevo(2, "Cien años de soledad", "García Márquez", "novela", 470, true)

	if err := l.Actualizar("  Cien años  ", "GGM", "novela", 480); err != nil {
		t.Fatalf("Actualizar falló: %v", err)
	}
	if l.Titulo() != "Cien años" || l.Paginas() != 480 {
		t.Errorf("no se actualizó: titulo=%q paginas=%d", l.Titulo(), l.Paginas())
	}
	if l.ID() != 2 || !l.Disponible() {
		t.Error("Actualizar no debe tocar ID ni disponibilidad")
	}
}

func TestActualizarInvalidoNoCambiaNada(t *testing.T) {
	l, _ := Nuevo(2, "Cien años de soledad", "García Márquez", "novela", 470, true)

	if err := l.Actualizar("", "x", "x", 100); !errors.Is(err, ErrTituloVacio) {
		t.Errorf("error = %v, esperado ErrTituloVacio", err)
	}
	if err := l.Actualizar("Nuevo", "x", "x", 0); !errors.Is(err, ErrPaginasInvalidas) {
		t.Errorf("error = %v, esperado ErrPaginasInvalidas", err)
	}
	if l.Titulo() != "Cien años de soledad" || l.Paginas() != 470 {
		t.Error("una actualización inválida no debe modificar el libro")
	}
}

func TestBuscar(t *testing.T) {
	lista := CatalogoInicial()

	l, err := Buscar(lista, 3)
	if err != nil || l.Titulo() != "El principito" {
		t.Errorf("Buscar(3) = %v, %v", l.Titulo(), err)
	}
	if _, err := Buscar(lista, 99); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("Buscar(99): error = %v, esperado ErrNoEncontrado", err)
	}
}

func TestDisponiblesYPorGenero(t *testing.T) {
	lista := CatalogoInicial()

	if n := len(Disponibles(lista)); n != 3 {
		t.Errorf("Disponibles = %d, esperado 3", n)
	}
	if n := len(PorGenero(lista, "novela")); n != 2 {
		t.Errorf("PorGenero(novela) = %d, esperado 2", n)
	}
	if n := len(PorGenero(lista, "poesia")); n != 0 {
		t.Errorf("PorGenero(poesia) = %d, esperado 0", n)
	}
}
