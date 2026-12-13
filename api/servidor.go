package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"biblioteca/libros"
	"biblioteca/prestamos"
)

type Servidor struct {
	almacen *Almacen
}

func NuevoServidor(a *Almacen) *Servidor {
	return &Servidor{almacen: a}
}

// Rutas registra los 8 servicios web.
func (s *Servidor) Rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /libros", s.listarLibros)                       // 1
	mux.HandleFunc("GET /libros/{id}", s.obtenerLibro)                  // 2
	mux.HandleFunc("POST /libros", s.crearLibro)                        // 3
	mux.HandleFunc("PUT /libros/{id}", s.actualizarLibro)               // 4
	mux.HandleFunc("DELETE /libros/{id}", s.eliminarLibro)              // 5
	mux.HandleFunc("POST /prestamos", s.crearPrestamo)                  // 6
	mux.HandleFunc("POST /prestamos/{id}/devolver", s.devolverPrestamo) // 7
	mux.HandleFunc("GET /reportes", s.reporte)                          // 8
	return mux
}

// ---- Utilidades ----

type libroEntrada struct {
	Titulo  string `json:"titulo"`
	Autor   string `json:"autor"`
	Genero  string `json:"genero"`
	Paginas int    `json:"paginas"`
}

type prestamoEntrada struct {
	LibroID int    `json:"libro_id"`
	Usuario string `json:"usuario"`
	Dias    int    `json:"dias"`
}

func leerJSON(r *http.Request, destino any) error {
	if err := json.NewDecoder(r.Body).Decode(destino); err != nil {
		return errors.New("JSON inválido")
	}
	return nil
}

func idDeRuta(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return 0, errors.New("el id debe ser un número")
	}
	return id, nil
}

// codigoHTTP traduce los errores de tus paquetes a códigos HTTP.
func codigoHTTP(err error) int {
	switch {
	case errors.Is(err, libros.ErrNoEncontrado), errors.Is(err, ErrPrestamoNoEncontrado):
		return http.StatusNotFound // 404
	case errors.Is(err, prestamos.ErrNoDisponible),
		errors.Is(err, prestamos.ErrYaDevuelto),
		errors.Is(err, libros.ErrYaPrestado),
		errors.Is(err, libros.ErrYaDisponible):
		return http.StatusConflict // 409
	default:
		return http.StatusBadRequest // 400
	}
}

// ---- Servicios de libros ----

// GET /libros?genero=novela&disponible=true
func (s *Servidor) listarLibros(w http.ResponseWriter, r *http.Request) {
	lista := s.almacen.Catalogo()
	if genero := r.URL.Query().Get("genero"); genero != "" {
		lista = libros.PorGenero(lista, genero)
	}
	if r.URL.Query().Get("disponible") == "true" {
		lista = libros.Disponibles(lista)
	}
	escribirJSON(w, http.StatusOK, aLibrosJSON(lista))
}

// GET /libros/{id}
func (s *Servidor) obtenerLibro(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		escribirError(w, http.StatusBadRequest, err)
		return
	}
	libro, err := s.almacen.BuscarLibro(id)
	if err != nil {
		escribirError(w, codigoHTTP(err), err)
		return
	}
	escribirJSON(w, http.StatusOK, aLibroJSON(libro))
}

// POST /libros
func (s *Servidor) crearLibro(w http.ResponseWriter, r *http.Request) {
	var in libroEntrada
	if err := leerJSON(r, &in); err != nil {
		escribirError(w, http.StatusBadRequest, err)
		return
	}
	libro, err := s.almacen.AgregarLibro(in.Titulo, in.Autor, in.Genero, in.Paginas)
	if err != nil {
		escribirError(w, codigoHTTP(err), err)
		return
	}
	escribirJSON(w, http.StatusCreated, aLibroJSON(libro))
}

// PUT /libros/{id}
func (s *Servidor) actualizarLibro(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		escribirError(w, http.StatusBadRequest, err)
		return
	}
	var in libroEntrada
	if err := leerJSON(r, &in); err != nil {
		escribirError(w, http.StatusBadRequest, err)
		return
	}
	libro, err := s.almacen.ActualizarLibro(id, in.Titulo, in.Autor, in.Genero, in.Paginas)
	if err != nil {
		escribirError(w, codigoHTTP(err), err)
		return
	}
	escribirJSON(w, http.StatusOK, aLibroJSON(libro))
}

// DELETE /libros/{id}
func (s *Servidor) eliminarLibro(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		escribirError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.almacen.EliminarLibro(id); err != nil {
		escribirError(w, codigoHTTP(err), err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- Servicios de préstamos ----

// POST /prestamos
func (s *Servidor) crearPrestamo(w http.ResponseWriter, r *http.Request) {
	var in prestamoEntrada
	if err := leerJSON(r, &in); err != nil {
		escribirError(w, http.StatusBadRequest, err)
		return
	}
	p, err := s.almacen.Prestar(in.LibroID, in.Usuario, in.Dias)
	if err != nil {
		escribirError(w, codigoHTTP(err), err)
		return
	}
	escribirJSON(w, http.StatusCreated, aPrestamoJSON(p))
}

// POST /prestamos/{id}/devolver
func (s *Servidor) devolverPrestamo(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		escribirError(w, http.StatusBadRequest, err)
		return
	}
	p, err := s.almacen.Devolver(id)
	if err != nil {
		escribirError(w, codigoHTTP(err), err)
		return
	}
	escribirJSON(w, http.StatusOK, aPrestamoJSON(p))
}

// ---- Reporte ----

// GET /reportes
func (s *Servidor) reporte(w http.ResponseWriter, r *http.Request) {
	escribirJSON(w, http.StatusOK, s.almacen.Resumen())
}
