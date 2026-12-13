package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
)

// Escenario: un usuario crea un libro, lo presta, lo devuelve y lo elimina.
// Se revisa el estado del sistema después de cada paso.
func TestAceptacionCicloCompletoDeUnLibro(t *testing.T) {
	h := nuevoServidorDePrueba()

	// 1. Crear el libro.
	rec := llamar(t, h, "POST", "/libros", map[string]any{
		"titulo": "Pedro Páramo", "autor": "Juan Rulfo", "genero": "novela", "paginas": 128,
	})
	esperarCodigo(t, rec, http.StatusCreated)
	var libro LibroJSON
	json.Unmarshal(rec.Body.Bytes(), &libro)
	if !libro.Disponible {
		t.Fatal("un libro nuevo debe estar disponible")
	}
	rutaLibro := "/libros/" + itoa(libro.ID)

	// 2. Aparece en el catálogo de disponibles.
	rec = llamar(t, h, "GET", "/libros?disponible=true", nil)
	var disponibles []LibroJSON
	json.Unmarshal(rec.Body.Bytes(), &disponibles)
	if len(disponibles) != 4 {
		t.Fatalf("disponibles = %d, esperado 4 (3 iniciales + el nuevo)", len(disponibles))
	}

	// 3. Prestarlo.
	rec = llamar(t, h, "POST", "/prestamos", map[string]any{"libro_id": libro.ID, "usuario": "oliver", "dias": 7})
	esperarCodigo(t, rec, http.StatusCreated)
	var prestamo PrestamoJSON
	json.Unmarshal(rec.Body.Bytes(), &prestamo)
	rutaDevolver := "/prestamos/" + itoa(prestamo.ID) + "/devolver"

	// 4. El libro quedó no disponible y el reporte lo refleja.
	rec = llamar(t, h, "GET", rutaLibro, nil)
	json.Unmarshal(rec.Body.Bytes(), &libro)
	if libro.Disponible {
		t.Error("después de prestar, el libro debe estar no disponible")
	}
	if r := leerReporte(t, h); r.PrestamosActivos != 1 || r.LibrosDisponibles != 3 {
		t.Errorf("reporte tras prestar: %+v", r)
	}

	// 5. Devolverlo.
	esperarCodigo(t, llamar(t, h, "POST", rutaDevolver, nil), http.StatusOK)
	rec = llamar(t, h, "GET", rutaLibro, nil)
	json.Unmarshal(rec.Body.Bytes(), &libro)
	if !libro.Disponible {
		t.Error("después de devolver, el libro debe volver a estar disponible")
	}
	if r := leerReporte(t, h); r.PrestamosActivos != 0 || r.PrestamosTotales != 1 || r.LibrosDisponibles != 4 {
		t.Errorf("reporte tras devolver: %+v", r)
	}

	// 6. Eliminarlo.
	esperarCodigo(t, llamar(t, h, "DELETE", rutaLibro, nil), http.StatusNoContent)
	esperarCodigo(t, llamar(t, h, "GET", rutaLibro, nil), http.StatusNotFound)
}

func leerReporte(t *testing.T, h http.Handler) Resumen {
	t.Helper()
	rec := llamar(t, h, "GET", "/reportes", nil)
	esperarCodigo(t, rec, http.StatusOK)
	var r Resumen
	json.Unmarshal(rec.Body.Bytes(), &r)
	return r
}

func itoa(n int) string { return strconv.Itoa(n) }
