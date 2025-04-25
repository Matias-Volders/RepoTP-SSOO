package main

import (
	"fmt"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/utils"
)

// variables globales
var nuevoPCB utils.PCB

// Esta función se va a ejecutar cuando alguien haga una solicitud a /handshake y va a responder "soy el kernel"
func manejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy el Kernel y estoy leyendo")
}

// declaro la cola NEW que seria como la fila del supermercado a la que van los procesos
var colaNew []utils.PCB
//cola de procesos que ya estan listos para jeecturase
var colaReady []utils.PCB


func main() {
	// Handshakes de inicio
	utils.HacerHandshake("CPU", "localhost", 8004)
	utils.HacerHandshake("Memoria", "localhost", 8002)
	utils.HacerHandshake("IO", "localhost", 8003)

	// Entra un proceso y decide dónde ponerlo
	nuevoProceso := utils.CrearPCB(1, "NEW")
	colaNew = append(colaNew, nuevoProceso)
	fmt.Println("🆕 Proceso agregado a la cola NEW:", nuevoProceso)

	// 🔥 Le pedimos a Memoria que lo cree
	utils.EnviarProcesoAMemoria(nuevoProceso.PID, 64)

	// Asocia la URL "/handshake" con la función ManejarHandshake
	http.HandleFunc("/handshake", utils.ManejarHandshake)

	// Levanta el servidor HTTP
	http.ListenAndServe(":8001", nil)
}
