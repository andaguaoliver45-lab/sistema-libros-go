// Biblioteca Digital - Sistema de gestión de libros electrónicos con programación funcional.
// Ejecutar desde esta carpeta: go run .
package main

import (
	"errors"
	"fmt"

	"biblioteca/lectura"
	"biblioteca/libros"
	"biblioteca/prestamos"
	"biblioteca/reportes"
)

func main() {
	fmt.Println("===== BIBLIOTECA DIGITAL =====")

	// Módulo libros
	catalogo := libros.CatalogoInicial()
	fmt.Println("Disponibles:", libros.Titulos(libros.Disponibles(catalogo)))
	fmt.Println("Novelas:", libros.Titulos(libros.PorGenero(catalogo, "novela")))

	l, err := libros.Buscar(catalogo, 1)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Buscar ID 1:", l.Titulo())

	// Error esperado: libro que no existe
	if _, err = libros.Buscar(catalogo, 99); errors.Is(err, libros.ErrNoEncontrado) {
		fmt.Println("Error esperado:", err)
	}

	// Módulo prestamos
	p1, err := prestamos.Prestar(1, l, "Oliver", 7)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	catalogo = libros.CambiarDisponibilidad(catalogo, 1, false)
	fmt.Println("Préstamo", p1.ID(), "de", l.Titulo(), "->", p1.Estado())

	// Error esperado: 1984 no está disponible
	l4, err := libros.Buscar(catalogo, 4)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	if _, err = prestamos.Prestar(2, l4, "Ana", 7); errors.Is(err, prestamos.ErrNoDisponible) {
		fmt.Println("Intento de prestar 1984:", err)
	}

	multaDiaria := prestamos.Multa(0.25)
	fmt.Printf("Multa por 3 días de retraso: $%.2f\n", multaDiaria(3))

	// Módulo lectura
	progreso, err := lectura.NuevoProgreso(l)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	progreso, err = lectura.Avanzar(progreso, 55)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Progreso de %s: %.1f%%\n", l.Titulo(), lectura.Porcentaje(progreso))

	// Módulo reportes
	p2, err := prestamos.Devolver(p1)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	todos := []prestamos.Prestamo{p1, p2}
	fmt.Println("Préstamos activos:", len(reportes.Activos(todos)))
	fmt.Printf("Total multas: $%.2f\n", reportes.TotalMultas([]int{3, 0, 5}, multaDiaria))
}
