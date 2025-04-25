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

func main() {
	// Handshakes de inicio
	utils.HacerHandshake("CPU", "localhost", 8004)
	utils.HacerHandshake("Memoria", "localhost", 8002)
	utils.HacerHandshake("IO", "localhost", 8003)

	// Asi se veria cuando entra un nuevo proceso, es para probar
	nuevoProceso := utils.PCB{
		PID:          1,
		PC:           0,
		EstadoActual: "NEW",
	}

	colaNew = append(colaNew, nuevoProceso)

	fmt.Println("🆕 Proceso agregado a la cola NEW:", nuevoProceso)

	// Asocia la URL "/handshake" con la función ManejarHandshake
	http.HandleFunc("/handshake", utils.ManejarHandshake)

	// Levanta el servidor HTTP
	http.ListenAndServe(":8001", nil)
}
