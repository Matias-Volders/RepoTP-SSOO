package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/utils"
)

func iniciarProcesoHandler(w http.ResponseWriter, r *http.Request) {
	// Crear un nuevo PCB
	nuevoProceso := utils.CrearPCB(len(utils.ColaNew)+1, "NEW")

	// Agregar a la cola New
	utils.ColaNew = append(utils.ColaNew, nuevoProceso)
	log.Printf("🆕 Proceso agregado a Cola New: %+v\n", nuevoProceso)

	// Pedir a Memoria que lo inicialice
	utils.EnviarProcesoAMemoria(nuevoProceso.PID, 64) // 64 es tamaño de ejemplo

	// Si todo OK, moverlo a Ready
	utils.ColaReady = append(utils.ColaReady, nuevoProceso)
	log.Printf("✅ Proceso movido a Cola Ready: %+v\n", nuevoProceso)

	// Responder OK
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "Proceso creado y listo en Ready")
}

func main() {
	// Handshakes de inicio
	utils.HacerHandshake("CPU", "localhost", 8004)
	utils.HacerHandshake("Memoria", "localhost", 8002)
	utils.HacerHandshake("IO", "localhost", 8003)

	/* VAMOS A PONER ESTO EN LA FUNCION iniciarProcesoHandler

	// Entra un proceso y decide dónde ponerlo
	nuevoProceso := utils.CrearPCB(1, "NEW")
	utils.ColaNew = append(utils.ColaNew, nuevoProceso)
	fmt.Println("🆕 Proceso agregado a la cola NEW:", nuevoProceso)

	// 🔥 Le pedimos a Memoria que lo cree
	utils.EnviarProcesoAMemoria(nuevoProceso.PID, 64)
	*/

	// Asocia la URL "/handshake" con la función ManejarHandshake
	http.HandleFunc("/handshake", utils.ManejarHandshake)
	http.HandleFunc("/iniciar_proceso", iniciarProcesoHandler)

	// Levanta el servidor HTTP
	fmt.Println("Kernel escuchando en puerto 8001...")
	http.ListenAndServe(":8001", nil)

}
