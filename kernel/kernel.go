package main

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"

	//"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/kernel/utils"
)

// Handler para la creación de procesos cuando CPU o algún otro módulo lo solicite
/*
func iniciarProcesoHandler(w http.ResponseWriter, r *http.Request) {
	// Crear un nuevo PCB
	nuevoProceso := utils.CrearPCB(len(utils.ColaNew)+1, "NEW")

	// Agregarlo a la cola NEW
	utils.ColaNew = append(utils.ColaNew, nuevoProceso)
	log.Printf("Proceso agregado a Cola NEW: %+v\n", nuevoProceso)

	// Pedir a Memoria que lo inicialice (por ahora enviamos un tamaño fijo de 64)
	utils.EnviarProcesoAMemoria(nuevoProceso.PID, 64, "scripts/proceso1.txt")

	// Responder al módulo que hizo la solicitud
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "Proceso creado y listo en READY")
}
*/
func main() {
	// Leer archivo de configuración
	config := utils.LeerConfig("kernel/configs/configFIFO.json")

	/*var rutaConfig string
	if len(os.Args) > 1 {
		rutaConfig = os.Args[1]
	} else {
		rutaConfig = "kernel/config.json" // valor por defecto
	}

	config := utils.LeerConfig(rutaConfig)
	globals.Configglobal = config*/ // DECIDE QUE ALGORITMO EMPIEZA

	/*
		rutaConfig := "kernel/config.json"
		configg := utils.CargarConfig(rutaConfig)
		globals.ConfigGlobal = configg
	*/

	// Inicializar logger
	InitLogger(config.LogLevel)
	Logger.Info("Kernel iniciado correctamente")

	utils.HacerHandshake("Memoria", config.IPMemoria, config.PuertoMemoria) //Es obligatorio

	// Inicializar canales
	utils.CPUsDisponibles = make(chan struct{}, 100)
	utils.CPUsDisponibles <- struct{}{}

	// Registrar rutas (endpoints)
	http.HandleFunc("/handshake", utils.ManejarHandshake)
	http.HandleFunc("/iniciar_proceso", utils.IniciarProcesoHandler)
	http.HandleFunc("/io_finalizado", utils.IoFinalizadoHandler)
	http.HandleFunc("/cpu_finalizo", utils.ProcesoDesdeCPUHandler)
	http.HandleFunc("/interrumpir", utils.ManejarInterrupcion)

	// Levantar servidor HTTP en una goroutine
	go func() {
		Logger.Info("Kernel escuchando en puerto 8001")
		err := http.ListenAndServe(fmt.Sprintf(":%d", config.PuertoKernel), nil)
		if err != nil {
			Logger.Error("No se pudo iniciar el servidor HTTP", "error", err)
			log.Fatal("No se pudo iniciar el servidor HTTP:", err)
		}
	}()

	/*
		// Esperar handshake de Memoria antes de seguir
		Logger.Info("Esperando conexión de Memoria...")
		<-globals.MemoriaListo
	*/
	Logger.Info("Memoria conectada. Creando proceso inicial...")
	utils.CrearProcesoInicial(os.Args)

	fmt.Println("Presioná ENTER para iniciar el Planificador de Largo Plazo...")
	bufio.NewReader(os.Stdin).ReadString('\n')

	// Iniciar planificadores
	Logger.Info("Iniciando planificadores")
	// Crear el proceso inicial

	go utils.PlanificadorLargoPlazo()
	//bufio.NewReader(os.Stdin).ReadString('\n') //para probarr

	go utils.PlanificadorCortoPlazo()

	// Evitar que el main termine
	select {}
}
