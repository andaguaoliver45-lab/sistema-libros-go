package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// nuevoServidorDePrueba crea una API con un almacén nuevo en cada prueba,
// así las pruebas no se afectan entre sí.
func nuevoServidorDePrueba() http.Handler {
	return NuevoServidor(NuevoAlmacen()).Rutas()
}

// llamar manda una solicitud al handler y devuelve la respuesta.
func llamar(t *testing.T, h http.Handler, metodo, ruta string, cuerpo any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if cuerpo != nil {
		if err := json.NewEncoder(&buf).Encode(cuerpo); err != nil {
			t.Fatalf("no se pudo codificar el cuerpo: %v", err)
		}
	}
	req := httptest.NewRequest(metodo, ruta, &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func esperarCodigo(t *testing.T, rec *httptest.ResponseRecorder, esperado int) {
	t.Helper()
	if rec.Code != esperado {
		t.Fatalf("código = %d, esperado %d. Cuerpo: %s", rec.Code, esperado, rec.Body.String())
	}
}

func TestListarLibros(t *testing.T) {
	h := nuevoServidorDePrueba()

	rec := llamar(t, h, "GET", "/libros", nil)
	esperarCodigo(t, rec, http.StatusOK)

	var lista []LibroJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &lista); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if len(lista) != 4 {
		t.Errorf("libros = %d, esperado 4", len(lista))
	}
}

func TestListarLibrosConFiltros(t *testing.T) {
	h := nuevoServidorDePrueba()

	casos := []struct {
		ruta     string
		esperado int
	}{
		{"/libros?disponible=true", 3},
		{"/libros?genero=novela", 2},
		{"/libros?genero=novela&disponible=true", 2},
		{"/libros?genero=poesia", 0},
	}
	for _, c := range casos {
		rec := llamar(t, h, "GET", c.ruta, nil)
		esperarCodigo(t, rec, http.StatusOK)
		var lista []LibroJSON
		json.Unmarshal(rec.Body.Bytes(), &lista)
		if len(lista) != c.esperado {
			t.Errorf("%s: libros = %d, esperado %d", c.ruta, len(lista), c.esperado)
		}
	}
}

func TestObtenerLibro(t *testing.T) {
	h := nuevoServidorDePrueba()

	rec := llamar(t, h, "GET", "/libros/1", nil)
	esperarCodigo(t, rec, http.StatusOK)
	var l LibroJSON
	json.Unmarshal(rec.Body.Bytes(), &l)
	if l.Titulo != "Huasipungo" {
		t.Errorf("título = %q, esperado Huasipungo", l.Titulo)
	}

	esperarCodigo(t, llamar(t, h, "GET", "/libros/99", nil), http.StatusNotFound)
	esperarCodigo(t, llamar(t, h, "GET", "/libros/abc", nil), http.StatusBadRequest)
}

func TestCrearLibro(t *testing.T) {
	h := nuevoServidorDePrueba()

	rec := llamar(t, h, "POST", "/libros", map[string]any{
		"titulo": "Pedro Páramo", "autor": "Juan Rulfo", "genero": "novela", "paginas": 128,
	})
	esperarCodigo(t, rec, http.StatusCreated)
	var l LibroJSON
	json.Unmarshal(rec.Body.Bytes(), &l)
	if l.ID != 5 || !l.Disponible {
		t.Errorf("libro creado = %+v, esperado id 5 y disponible", l)
	}

	// Validaciones: título vacío y páginas inválidas dan 400.
	esperarCodigo(t, llamar(t, h, "POST", "/libros", map[string]any{
		"titulo": "", "autor": "x", "genero": "x", "paginas": 10,
	}), http.StatusBadRequest)
	esperarCodigo(t, llamar(t, h, "POST", "/libros", map[string]any{
		"titulo": "X", "autor": "x", "genero": "x", "paginas": 0,
	}), http.StatusBadRequest)
}

func TestActualizarLibro(t *testing.T) {
	h := nuevoServidorDePrueba()

	rec := llamar(t, h, "PUT", "/libros/2", map[string]any{
		"titulo": "Cien años de soledad", "autor": "GGM", "genero": "novela", "paginas": 480,
	})
	esperarCodigo(t, rec, http.StatusOK)
	var l LibroJSON
	json.Unmarshal(rec.Body.Bytes(), &l)
	if l.Paginas != 480 {
		t.Errorf("páginas = %d, esperado 480", l.Paginas)
	}

	esperarCodigo(t, llamar(t, h, "PUT", "/libros/99", map[string]any{
		"titulo": "X", "autor": "x", "genero": "x", "paginas": 10,
	}), http.StatusNotFound)
	esperarCodigo(t, llamar(t, h, "PUT", "/libros/2", map[string]any{
		"titulo": "", "autor": "x", "genero": "x", "paginas": 10,
	}), http.StatusBadRequest)
}

func TestEliminarLibro(t *testing.T) {
	h := nuevoServidorDePrueba()

	esperarCodigo(t, llamar(t, h, "DELETE", "/libros/3", nil), http.StatusNoContent)
	esperarCodigo(t, llamar(t, h, "GET", "/libros/3", nil), http.StatusNotFound)
	esperarCodigo(t, llamar(t, h, "DELETE", "/libros/3", nil), http.StatusNotFound)
}

func TestPrestarYDevolver(t *testing.T) {
	h := nuevoServidorDePrueba()

	rec := llamar(t, h, "POST", "/prestamos", map[string]any{"libro_id": 1, "usuario": "oliver", "dias": 7})
	esperarCodigo(t, rec, http.StatusCreated)
	var p PrestamoJSON
	json.Unmarshal(rec.Body.Bytes(), &p)
	if p.Estado != "activo" {
		t.Errorf("estado = %q, esperado activo", p.Estado)
	}

	// El mismo libro ya no se puede prestar: 409.
	esperarCodigo(t, llamar(t, h, "POST", "/prestamos", map[string]any{"libro_id": 1, "usuario": "ana", "dias": 3}), http.StatusConflict)

	// Devolver: 200 la primera vez, 409 la segunda.
	esperarCodigo(t, llamar(t, h, "POST", "/prestamos/1/devolver", nil), http.StatusOK)
	esperarCodigo(t, llamar(t, h, "POST", "/prestamos/1/devolver", nil), http.StatusConflict)
}

func TestPrestamoErrores(t *testing.T) {
	h := nuevoServidorDePrueba()

	// Libro inexistente: 404.
	esperarCodigo(t, llamar(t, h, "POST", "/prestamos", map[string]any{"libro_id": 99, "usuario": "x", "dias": 3}), http.StatusNotFound)
	// Libro ya prestado de inicio (el 4 está en false): 409.
	esperarCodigo(t, llamar(t, h, "POST", "/prestamos", map[string]any{"libro_id": 4, "usuario": "x", "dias": 3}), http.StatusConflict)
	// Usuario vacío y días inválidos: 400.
	esperarCodigo(t, llamar(t, h, "POST", "/prestamos", map[string]any{"libro_id": 1, "usuario": "", "dias": 3}), http.StatusBadRequest)
	esperarCodigo(t, llamar(t, h, "POST", "/prestamos", map[string]any{"libro_id": 1, "usuario": "x", "dias": 0}), http.StatusBadRequest)
	// Devolver un préstamo que no existe: 404.
	esperarCodigo(t, llamar(t, h, "POST", "/prestamos/99/devolver", nil), http.StatusNotFound)
}

func TestReporte(t *testing.T) {
	h := nuevoServidorDePrueba()
	llamar(t, h, "POST", "/prestamos", map[string]any{"libro_id": 1, "usuario": "oliver", "dias": 7})

	rec := llamar(t, h, "GET", "/reportes", nil)
	esperarCodigo(t, rec, http.StatusOK)
	var r Resumen
	json.Unmarshal(rec.Body.Bytes(), &r)
	if r.TotalLibros != 4 || r.LibrosDisponibles != 2 || r.PrestamosTotales != 1 || r.PrestamosActivos != 1 {
		t.Errorf("resumen inesperado: %+v", r)
	}
}

func TestJSONInvalido(t *testing.T) {
	h := nuevoServidorDePrueba()

	req := httptest.NewRequest("POST", "/libros", bytes.NewBufferString("{esto no es json"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	esperarCodigo(t, rec, http.StatusBadRequest)
}
