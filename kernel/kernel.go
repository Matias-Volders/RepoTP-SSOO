package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/utils"
)

// Handler para la creación de procesos cuando CPU o algún otro módulo lo solicite
func iniciarProcesoHandler(w http.ResponseWriter, r *http.Request) {
	// Crear un nuevo PCB
	nuevoProceso := utils.CrearPCB(len(utils.ColaNew)+1, "NEW")

	// Agregarlo a la cola NEW
	utils.ColaNew = append(utils.ColaNew, nuevoProceso)
	log.Printf("🆕 Proceso agregado a Cola NEW: %+v\n", nuevoProceso)

	// Pedir a Memoria que lo inicialice (por ahora enviamos un tamaño fijo de 64)
	utils.EnviarProcesoAMemoria(nuevoProceso.PID, 64)

	// Moverlo directamente a la cola READY (esto lo vamos a mejorar cuando Memoria responda OK real)
	utils.ColaReady = append(utils.ColaReady, nuevoProceso)
	log.Printf("✅ Proceso movido a Cola READY: %+v\n", nuevoProceso)

	// Responder al módulo que hizo la solicitud
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "Proceso creado y listo en READY")
}

func main() {
	// 📥 Leer archivo de configuración
	config := utils.LeerConfig("kernel/config.json")

	// 🪵 Inicializar logger con el nivel definido en config.json
	InitLogger(config.LogLevel)
	Logger.Info("✅ Kernel iniciado correctamente")

	// 🔗 Handshakes de inicio: verificar conexión con CPU, Memoria e IO
	utils.HacerHandshake("CPU", config.IPCPU, config.PuertoCPU)
	utils.HacerHandshake("Memoria", config.IPMemoria, config.PuertoMemoria)
	utils.HacerHandshake("IO", config.IPIO, config.PuertoIO)

	// 🌐 Registrar las rutas (endpoints) que va a manejar el Kernel
	http.HandleFunc("/handshake", utils.ManejarHandshake)
	http.HandleFunc("/iniciar_proceso", iniciarProcesoHandler)

	// 🚀 Levantar el servidor HTTP en una goroutine para que no bloquee el main
	Logger.Info("🟢 Kernel escuchando en puerto 8001")
	go func() {
		err := http.ListenAndServe(":8001", nil)
		if err != nil {
			Logger.Error("❌ No se pudo iniciar el servidor HTTP", "error", err)
			log.Fatal("❌ No se pudo iniciar el servidor HTTP:", err)
		}
	}()

	go utils.PlanificadorLargoPlazo()
	go utils.PlanificadorCortoPlazo()

	// 🛑 Evitar que el main termine (el select vacío mantiene vivo el programa)
	select {}
}
