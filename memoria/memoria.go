package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/memoria/utils"
)

func main() {
	// Cargar configuración
	err := utils.CargarConfiguracion("memoria/config.json")
	if err != nil {
		log.Fatalf(" Error al cargar la configuración: %v", err)
	}

	// Asociar endpoints
	http.HandleFunc("/handshake", utils.ManejarHandshake)
	http.HandleFunc("/lectura", utils.HandlerLectura)
	http.HandleFunc("/init", utils.ManejarInit)

	// Imprime en consola que se levantó el servidor
	fmt.Println("Memoria escuchando en el puerto 8002...")

	// Inicia el servidor HTTP
	err = http.ListenAndServe(":8002", nil)
	if err != nil {
		log.Fatal("No se pudo iniciar el servidor Memoria: ", err)
	}
	InitLogger("DEBUG") // o "INFO"
	Logger.Info(" IO iniciada correctamente")
}
