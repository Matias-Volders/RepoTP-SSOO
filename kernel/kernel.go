package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/kernel/utils"
)

// Handler para la creación de procesos cuando CPU o algún otro módulo lo solicite
func iniciarProcesoHandler(w http.ResponseWriter, r *http.Request) {
	// Crear un nuevo PCB
	nuevoProceso := utils.CrearPCB(len(utils.ColaNew)+1, "NEW")

	// Agregarlo a la cola NEW
	utils.ColaNew = append(utils.ColaNew, nuevoProceso)
	log.Printf("Proceso agregado a Cola NEW: %+v\n", nuevoProceso)

	// Pedir a Memoria que lo inicialice (por ahora enviamos un tamaño fijo de 64)
	utils.EnviarProcesoAMemoria(nuevoProceso.PID, 64)

	// Responder al módulo que hizo la solicitud
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "Proceso creado y listo en READY")
}

func main() {
	fmt.Printf("1")

	// Leer archivo de configuración
	config := utils.LeerConfig("kernel/config.json")

	//utilizamos para poder usar links dinamicamente
	rutaConfig := "kernel/config.json"
	configg := utils.CargarConfig(rutaConfig)
	// Guardar en una variable global si querés que esté disponible en todo el kernel
	globals.ConfigGlobal = configg
	fmt.Printf("2")

	utils.CPUsDisponibles = make(chan struct{}, 100)
	utils.CPUsDisponibles <- struct{}{}    // la ponemos como libre

	fmt.Printf("3")
	// Inicializar logger con el nivel definido en config.json
	InitLogger(config.LogLevel)
	Logger.Info("Kernel iniciado correctamente")

	fmt.Printf("4")

	// Insertar esta línea después de leer la config y antes de los handshakes
	utils.CrearProcesoInicial(os.Args)

	fmt.Printf("5")

	// Handshakes de inicio: verificar conexión con CPU, Memoria e IO
	utils.HacerHandshake("CPU", config.IPCPU, config.PuertoCPU)//no
	utils.HacerHandshake("Memoria", config.IPMemoria, config.PuertoMemoria)
	utils.HacerHandshake("IO", config.IPIO, config.PuertoIO)//no


	// Registrar las rutas (endpoints) que va a manejar el Kernel
	http.HandleFunc("/handshake", utils.ManejarHandshake)
	http.HandleFunc("/iniciar_proceso", iniciarProcesoHandler)
	http.HandleFunc("/io_finalizado", utils.IoFinalizadoHandler)

	// Levantar el servidor HTTP en una goroutine para que no bloquee el main
	Logger.Info("Kernel escuchando en puerto 8001")
	go func() {
		err := http.ListenAndServe(":8001", nil)
		if err != nil {
			Logger.Error("No se pudo iniciar el servidor HTTP", "error", err)
			log.Fatal("No se pudo iniciar el servidor HTTP:", err)
		}
	}()
	Logger.Info("vamos a iniciar los planificadores")
	go utils.PlanificadorLargoPlazo()
	go utils.PlanificadorCortoPlazo()
	
	//endpoint para recibir lo que la CPU le dice cuando termina de ejecutar un proceso.
	http.HandleFunc("/cpu_finalizo", utils.ProcesoDesdeCPUHandler)
	
	// 🛑 Evitar que el main termine (el select vacío mantiene vivo el programa)
	select {}
}
