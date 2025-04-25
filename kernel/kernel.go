package main

import (
	"fmt"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/utils"
)

func main() {
	// Handshakes de inicio
	utils.HacerHandshake("CPU", "localhost", 8004)
	utils.HacerHandshake("Memoria", "localhost", 8002)
	utils.HacerHandshake("IO", "localhost", 8003)

	// Entra un proceso y decide dónde ponerlo
	nuevoProceso := utils.CrearPCB(1, "NEW")
	utils.ColaNew = append(utils.ColaNew, nuevoProceso)
	fmt.Println("🆕 Proceso agregado a la cola NEW:", nuevoProceso)

	// 🔥 Le pedimos a Memoria que lo cree
	utils.EnviarProcesoAMemoria(nuevoProceso.PID, 64)

	// Asocia la URL "/handshake" con la función ManejarHandshake
	http.HandleFunc("/handshake", utils.ManejarHandshake)

	// Levanta el servidor HTTP
	http.ListenAndServe(":8001", nil)
}
