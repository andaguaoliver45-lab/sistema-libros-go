package prestamos

import (
	"errors"
	"testing"

	"biblioteca/libros"
)

// libroFalso es un SEGUNDO tipo que cumple la interfaz Prestable
// (el primero es libros.Libro). Así la interfaz tiene 2 implementaciones.
type libroFalso struct {
	id         int
	titulo     string
	disponible bool
}

func (f libroFalso) ID() int          { return f.id }
func (f libroFalso) Titulo() string   { return f.titulo }
func (f libroFalso) Disponible() bool { return f.disponible }

// Comprobación en compilación: ambos tipos cumplen Prestable.
var (
	_ Prestable = libroFalso{}
	_ Prestable = libros.Libro{}
)

func TestPrestar(t *testing.T) {
	disponible := libroFalso{1, "Huasipungo", true}
	prestado := libroFalso{4, "1984", false}

	casos := []struct {
		nombre   string
		libro    Prestable
		usuario  string
		dias     int
		esperado error
	}{
		{"válido", disponible, "oliver", 7, nil},
		{"usuario vacío", disponible, "", 7, ErrUsuarioVacio},
		{"días cero", disponible, "oliver", 0, ErrDiasInvalidos},
		{"días negativos", disponible, "oliver", -3, ErrDiasInvalidos},
		{"libro no disponible", prestado, "oliver", 7, ErrNoDisponible},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p, err := Prestar(1, c.libro, c.usuario, c.dias)
			if !errors.Is(err, c.esperado) {
				t.Fatalf("error = %v, esperado %v", err, c.esperado)
			}
			if err == nil {
				if p.Estado() != EstadoActivo {
					t.Errorf("estado = %q, esperado %q", p.Estado(), EstadoActivo)
				}
				if p.LibroID() != c.libro.ID() || p.Usuario() != c.usuario || p.Dias() != c.dias {
					t.Errorf("datos del préstamo incorrectos: %+v", p)
				}
			}
		})
	}
}

func TestPrestarConLibroReal(t *testing.T) {
	// libros.Libro también cumple Prestable (implementación implícita).
	l, _ := libros.Nuevo(1, "Huasipungo", "Jorge Icaza", "novela", 220, true)
	p, err := Prestar(1, l, "oliver", 5)
	if err != nil {
		t.Fatalf("Prestar con libros.Libro falló: %v", err)
	}
	if p.LibroID() != 1 {
		t.Errorf("LibroID = %d, esperado 1", p.LibroID())
	}
}

func TestMetodoDevolverMuta(t *testing.T) {
	p, _ := Prestar(1, libroFalso{1, "Huasipungo", true}, "oliver", 7)

	if err := p.Devolver(); err != nil {
		t.Fatalf("Devolver falló: %v", err)
	}
	if p.Estado() != EstadoDevuelto {
		t.Errorf("estado = %q, esperado %q (el método debe mutar)", p.Estado(), EstadoDevuelto)
	}
	if err := p.Devolver(); !errors.Is(err, ErrYaDevuelto) {
		t.Errorf("segunda devolución: error = %v, esperado ErrYaDevuelto", err)
	}
}

func TestFuncionDevolverNoMutaOriginal(t *testing.T) {
	original, _ := Prestar(1, libroFalso{1, "Huasipungo", true}, "oliver", 7)

	copia, err := Devolver(original)
	if err != nil {
		t.Fatalf("Devolver falló: %v", err)
	}
	if copia.Estado() != EstadoDevuelto {
		t.Errorf("la copia debería estar devuelta, estado = %q", copia.Estado())
	}
	if original.Estado() != EstadoActivo {
		t.Errorf("el original no debe cambiar, estado = %q", original.Estado())
	}
	if _, err := Devolver(copia); !errors.Is(err, ErrYaDevuelto) {
		t.Errorf("error = %v, esperado ErrYaDevuelto", err)
	}
}

func TestMulta(t *testing.T) {
	multa := Multa(0.50)

	casos := []struct {
		diasRetraso int
		esperado    float64
	}{
		{-2, 0},
		{0, 0},
		{1, 0.50},
		{4, 2.00},
		{10, 5.00},
	}
	for _, c := range casos {
		if got := multa(c.diasRetraso); got != c.esperado {
			t.Errorf("multa(%d) = %.2f, esperado %.2f", c.diasRetraso, got, c.esperado)
		}
	}
}
