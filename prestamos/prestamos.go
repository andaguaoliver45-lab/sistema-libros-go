// Paquete prestamos: préstamo y devolución de libros.
package prestamos

import (
	"errors"
	"fmt"
)

const (
	EstadoActivo   = "activo"
	EstadoDevuelto = "devuelto"
)

var (
	ErrNoDisponible  = errors.New("el libro no está disponible")
	ErrUsuarioVacio  = errors.New("el usuario no puede estar vacío")
	ErrDiasInvalidos = errors.New("los días deben ser mayores a 0")
	ErrYaDevuelto    = errors.New("el préstamo ya fue devuelto")
)

// Prestable es una INTERFAZ: define lo mínimo que un préstamo necesita
// de un libro. Cualquier tipo con estos métodos la cumple (en Go es implícito),
// por eso libros.Libro funciona sin que este paquete importe a libros.
type Prestable interface {
	ID() int
	Titulo() string
	Disponible() bool
}

// Prestamo tiene campos privados; solo se crea con Prestar.
type Prestamo struct {
	id      int
	libroID int
	usuario string
	dias    int
	estado  string
}

// Getters
func (p Prestamo) ID() int         { return p.id }
func (p Prestamo) LibroID() int    { return p.libroID }
func (p Prestamo) Usuario() string { return p.usuario }
func (p Prestamo) Dias() int       { return p.dias }
func (p Prestamo) Estado() string  { return p.estado }

// Prestar valida los datos y devuelve el préstamo, o un error si algo falla.
func Prestar(id int, libro Prestable, usuario string, dias int) (Prestamo, error) {
	if usuario == "" {
		return Prestamo{}, ErrUsuarioVacio
	}
	if dias <= 0 {
		return Prestamo{}, ErrDiasInvalidos
	}
	if !libro.Disponible() {
		return Prestamo{}, fmt.Errorf("%q: %w", libro.Titulo(), ErrNoDisponible)
	}
	return Prestamo{id: id, libroID: libro.ID(), usuario: usuario, dias: dias, estado: EstadoActivo}, nil
}

// Devolver devuelve una COPIA del préstamo marcada como devuelta.
// Si ya estaba devuelto, retorna ErrYaDevuelto.
func Devolver(p Prestamo) (Prestamo, error) {
	if p.estado == EstadoDevuelto {
		return Prestamo{}, ErrYaDevuelto
	}
	p.estado = EstadoDevuelto
	return p, nil
}

// Devolver (método) muta el préstamo: lo marca como devuelto.
// Si ya estaba devuelto, retorna ErrYaDevuelto.
func (p *Prestamo) Devolver() error {
	if p.estado == EstadoDevuelto {
		return ErrYaDevuelto
	}
	p.estado = EstadoDevuelto
	return nil
}

// Multa es un closure: devuelve una función que calcula la multa con la tarifa dada.
func Multa(tarifaPorDia float64) func(diasRetraso int) float64 {
	return func(diasRetraso int) float64 {
		if diasRetraso <= 0 {
			return 0
		}
		return tarifaPorDia * float64(diasRetraso)
	}
}
