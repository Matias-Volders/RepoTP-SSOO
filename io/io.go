package main

import (
	//"bytes"
	//"encoding/json"
	"fmt"
	"log"
	"net/http"

	//"os"

	"github.com/sisoputnfrba/tp-golang/io/globals"
	"github.com/sisoputnfrba/tp-golang/io/utils"
)

// Esta función maneja solicitudes en /handshake
func manejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy el IO ")
	//logger.Println(":handshake: Handshake recibido")
}

// Función principal
func main() {

	globals.ConfigGlobal = utils.CargarConfig("io/config.json")

	http.HandleFunc("/handshake", manejarHandshake)
	http.HandleFunc("/io", utils.HandleIORequest)

	go func() {
		err := utils.HacerHandshakeConKernel("IO", "127.0.0.1", 8003)
		if err != nil {
			log.Println("❌ Error al hacer handshake con el Kernel:", err)
		}
	}()
	log.Printf("IO escuchando en %s...\n", "8003")
	log.Fatal(http.ListenAndServe(":8003", nil))
}
