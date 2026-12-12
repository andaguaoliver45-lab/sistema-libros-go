package api

import (
	"encoding/json"
	"net/http"

	"biblioteca/funcional"
	"biblioteca/libros"
	"biblioteca/prestamos"
)

// DTOs: campos públicos con tags para serializar a JSON.
type LibroJSON struct {
	ID         int    `json:"id"`
	Titulo     string `json:"titulo"`
	Autor      string `json:"autor"`
	Genero     string `json:"genero"`
	Paginas    int    `json:"paginas"`
	Disponible bool   `json:"disponible"`
}

type PrestamoJSON struct {
	ID      int    `json:"id"`
	LibroID int    `json:"libro_id"`
	Usuario string `json:"usuario"`
	Dias    int    `json:"dias"`
	Estado  string `json:"estado"`
}

func aLibroJSON(l libros.Libro) LibroJSON {
	return LibroJSON{l.ID(), l.Titulo(), l.Autor(), l.Genero(), l.Paginas(), l.Disponible()}
}

func aLibrosJSON(lista []libros.Libro) []LibroJSON {
	return funcional.Map(lista, aLibroJSON)
}

func aPrestamoJSON(p prestamos.Prestamo) PrestamoJSON {
	return PrestamoJSON{p.ID(), p.LibroID(), p.Usuario(), p.Dias(), p.Estado()}
}

type errorJSON struct {
	Error string `json:"error"`
}

func escribirJSON(w http.ResponseWriter, codigo int, datos any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(datos)
}

func escribirError(w http.ResponseWriter, codigo int, err error) {
	escribirJSON(w, codigo, errorJSON{Error: err.Error()})
}
