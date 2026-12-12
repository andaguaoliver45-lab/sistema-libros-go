package main

import (
	"fmt"
	"log"
	"net/http"

	"biblioteca/api"
)

func main() {
	servidor := api.NuevoServidor(api.NuevoAlmacen())
	fmt.Println("Servidor escuchando en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", servidor.Rutas()))
}
