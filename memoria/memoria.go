package main

import (
	"fmt"
	"log"
	"net/http"
)

// Esta función maneja solicitudes en /handshake
func manejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy la Memoria ")
}

// Función principal
func main() {
	// Asocia la URL "/handshake" con la función manejarHandshake
	http.HandleFunc("/handshake", manejarHandshake)

	// Imprime en consola que se levantó el servidor
	fmt.Println("Memoria escuchando en el puerto 8002...")

	// Inicia el servidor HTTP en el puerto 8002
	err := http.ListenAndServe(":8002", nil)
	if err != nil {
		log.Fatal("No se pudo iniciar el servidor Memoria: ", err)

	func handlerLectura(w http.ResponseWriter, r *http.Request) {
	var pedido LecturaMemoria
	_ = json.NewDecoder(r.Body).Decode(&pedido)

	// hacer la lectura, etc.
	fmt.Printf("Lectura solicitada de PID %d en direccion %d\n", pedido.PID, pedido.Direccion)
}

	}
}
