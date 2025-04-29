package main

import (
	"fmt"
	"log"
	"net/http"
)

// Esta función maneja solicitudes en /handshake
func manejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy el IO ")
}

// Función principal
func main() {
	// Asocia la URL "/handshake" con la función manejarHandshake
	http.HandleFunc("/handshake", manejarHandshake)

	// Imprime en consola que se levantó el servidor
	fmt.Println("IO escuchando en el puerto 8003...")

	// Inicia el servidor HTTP en el puerto 8003
	err := http.ListenAndServe(":8003", nil)
	if err != nil {
		log.Fatal("No se pudo iniciar el servidor IO: ", err)
	}

	InitLogger("DEBUG") // o "INFO"
	Logger.Info(" IO iniciada correctamente")
}
