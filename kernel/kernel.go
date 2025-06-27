package main

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/kernel/utils"
)

func main() {
	// Leer archivo de configuración
	config := utils.LeerConfig("kernel/configs/configFIFO.json")

	// Inicializar logger
	InitLogger(config.LogLevel)
	Logger.Info("Kernel iniciado correctamente")

	utils.HacerHandshake("Memoria", config.IPMemoria, config.PuertoMemoria)

	// Inicializar canales
	utils.CPUsDisponibles = make(chan struct{}, 100)
	utils.CPUsDisponibles <- struct{}{}

	// Registrar rutas (endpoints)
	http.HandleFunc("/handshake", utils.ManejarHandshake)
	http.HandleFunc("/iniciar_proceso", utils.IniciarProcesoHandler)
	http.HandleFunc("/io_finalizado", utils.IoFinalizadoHandler)
	http.HandleFunc("/cpu_finalizo", utils.ProcesoDesdeCPUHandler)
	http.HandleFunc("/interrumpir", utils.ManejarInterrupcion)

	go func() {
		Logger.Info("Kernel escuchando en puerto 8001")
		err := http.ListenAndServe(fmt.Sprintf(":%d", config.PuertoKernel), nil)
		if err != nil {
			Logger.Error("No se pudo iniciar el servidor HTTP", "error", err)
			log.Fatal("No se pudo iniciar el servidor HTTP:", err)
		}
	}()

	Logger.Info("Memoria conectada. Creando proceso inicial...")
	utils.CrearProcesoInicial(os.Args)

	fmt.Println("Presioná ENTER para iniciar el Planificador de Largo Plazo...")
	bufio.NewReader(os.Stdin).ReadString('\n')

	// Iniciar planificadores
	Logger.Info("Iniciando planificadores")
	// Crear el proceso inicial

	go utils.PlanificadorLargoPlazo()

	go utils.PlanificadorCortoPlazo()

	// Evitar que el main termine
	select {}
}
