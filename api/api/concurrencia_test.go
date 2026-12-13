package api

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"biblioteca/prestamos"
)

// 50 goroutines intentan prestar el MISMO libro a la vez.
// Solo una debe ganar; las otras 49 reciben ErrNoDisponible.
func TestConcurrenciaPrestarElMismoLibro(t *testing.T) {
	a := NuevoAlmacen()
	const n = 50

	var wg sync.WaitGroup
	inicio := make(chan struct{})
	resultados := make(chan error, n)

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-inicio // todas arrancan juntas
			_, err := a.Prestar(1, "usuario", 7)
			resultados <- err
		}()
	}
	close(inicio)
	wg.Wait()
	close(resultados)

	exitos, conflictos := 0, 0
	for err := range resultados {
		switch {
		case err == nil:
			exitos++
		case errors.Is(err, prestamos.ErrNoDisponible):
			conflictos++
		default:
			t.Errorf("error inesperado: %v", err)
		}
	}
	if exitos != 1 || conflictos != n-1 {
		t.Errorf("éxitos = %d, conflictos = %d; esperado 1 y %d", exitos, conflictos, n-1)
	}
	if r := a.Resumen(); r.PrestamosTotales != 1 || r.PrestamosActivos != 1 {
		t.Errorf("resumen inconsistente: %+v", r)
	}
}

// Lo mismo, pero por HTTP: 50 solicitudes POST /prestamos simultáneas.
func TestConcurrenciaHTTPPrestarElMismoLibro(t *testing.T) {
	h := nuevoServidorDePrueba()
	const n = 50

	var wg sync.WaitGroup
	inicio := make(chan struct{})
	codigos := make(chan int, n)

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-inicio
			cuerpo := bytes.NewBufferString(`{"libro_id":3,"usuario":"u","dias":7}`)
			req := httptest.NewRequest("POST", "/prestamos", cuerpo)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			codigos <- rec.Code
		}()
	}
	close(inicio)
	wg.Wait()
	close(codigos)

	creados, conflictos := 0, 0
	for c := range codigos {
		switch c {
		case http.StatusCreated:
			creados++
		case http.StatusConflict:
			conflictos++
		default:
			t.Errorf("código inesperado: %d", c)
		}
	}
	if creados != 1 || conflictos != n-1 {
		t.Errorf("201 = %d, 409 = %d; esperado 1 y %d", creados, conflictos, n-1)
	}
}

// Lectores y escritores mezclados: el detector de carreras (-race)
// avisa si Catalogo() compartiera memoria con las escrituras.
func TestConcurrenciaLecturasYEscrituras(t *testing.T) {
	a := NuevoAlmacen()
	var wg sync.WaitGroup

	for i := 0; i < 20; i++ {
		wg.Add(3)
		go func() {
			defer wg.Done()
			a.AgregarLibro("Libro", "Autor", "novela", 100)
		}()
		go func() {
			defer wg.Done()
			for _, l := range a.Catalogo() {
				_ = l.Titulo()
			}
		}()
		go func() {
			defer wg.Done()
			_ = a.Resumen()
		}()
	}
	wg.Wait()

	if got := len(a.Catalogo()); got != 24 {
		t.Errorf("libros = %d, esperado 24 (4 iniciales + 20 nuevos)", got)
	}
}
