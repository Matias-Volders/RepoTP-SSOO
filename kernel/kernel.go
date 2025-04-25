package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/utils"
)

// variables globales
var nuevoPCB utils.PCB

// Esta función se va a ejecutar cuando alguien haga una solicitud a /handshake y va a responder "soy el kernel"
func manejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy el Kernel y estoy leyendo")
}

func main() {
	// Asocia la URL "/handshake" con la función manejarHandshake
	http.HandleFunc("/handshake", manejarHandshake)

	// Imprime en consola que se levantó el servidor
	fmt.Println("Kernel escuchando en el puerto 8001...")

	// Inicia el servidor HTTP en el puerto 8001
	err := http.ListenAndServe(":8001", nil)
	if err != nil {
		log.Fatal("No se pudo iniciar el servidor Kernel: ", err)
	}

}
