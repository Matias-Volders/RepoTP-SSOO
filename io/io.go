package main

import (
	//"bytes"
	//"encoding/json"
	"fmt"
	"log"
	"net/http"

	//"os"
	//"time"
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
	// Asocia la URL "/handshake" con la función manejarHandshake
	http.HandleFunc("/handshake", manejarHandshake)
	globals.ConfigGlobal = utils.CargarConfig("io/config.json")

	http.HandleFunc("/io", utils.ManejarIO)
	// Imprime en consola que se levantó el servidor
	fmt.Println("IO escuchando en el puerto 8003...")

	//addr := fmt.Sprintf(":%d", globals.ConfigGlobal.PuertoIO)
	// Inicia el servidor HTTP en el puerto 8003
	err := http.ListenAndServe(":8003", nil)
	if err != nil {
		log.Fatal("No se pudo iniciar el servidor IO: ", err)
	}

	InitLogger("DEBUG") // o "INFO"
	Logger.Info(" IO iniciada correctamente")

	go func() {
		err := utils.HacerHandshakeConKernel(
			"IO",
			"127.0.0.1", // o usar globals.ConfigGlobal.IPLocal si lo agregás
			globals.ConfigGlobal.PuertoIO,
			globals.ConfigGlobal.NombreDispositivo,
		)
		if err != nil {
			fmt.Println("❌ Error enviando handshake al Kernel:", err)
		} else {
			fmt.Println("✅ IO registrado como", globals.ConfigGlobal.NombreDispositivo)
		}
	}()

}
