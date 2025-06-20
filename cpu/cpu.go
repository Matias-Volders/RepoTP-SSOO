package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/cpu/logger"
	"github.com/sisoputnfrba/tp-golang/cpu/utils"
)

var idCPU string

// Esta función maneja solicitudes en /handshake
func manejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy la CPU ")
}

/*
	func notificarFinEjecucion(pid int, motivo string) {
		url := "http://localhost:8001/cpu_finalizo"
		body := map[string]interface{}{
			"pid":    pid,
			"motivo": motivo,
		}
		jsonData, _ := json.Marshal(body)
		http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	}
*/
func notificarFinEjecucion(pid int, motivo string) {
	url := "http://localhost:8001/cpu_finalizo"

	body := map[string]interface{}{
		"pid":    pid,
		"motivo": motivo,
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		fmt.Printf("Error al serializar notificación de fin de ejecución: %v\n", err)
		return
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Error al notificar fin de ejecución al Kernel: %v\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("✅ Notificación enviada al Kernel: PID=%d, Motivo=%s\n", pid, motivo)
}

/*
	func notificarFinEjecucion(pid int, motivo string) {
		body := map[string]interface{}{
			"pid":    pid,
			"motivo": motivo,
		}

		jsonData, _ := json.Marshal(body)

		url := "http://localhost:8001/cpu_finalizo"
		//url := fmt.Sprintf("http://%s:%d/cpu_finalizo", utils.GlobalConfig.IPKernel, utils.GlobalConfig.PuertoKernel)

		resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			log.Printf("❌ Error al notificar al Kernel: %v", err)
			return
		}
		defer resp.Body.Close()

		log.Printf("✅ Proceso PID %d notificado al Kernel con motivo: %s", pid, motivo)
	}
*/
func manejarExec(w http.ResponseWriter, r *http.Request) {
	var pcb utils.PCB
	if err := json.NewDecoder(r.Body).Decode(&pcb); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	logger.Logger.Info("Recibí proceso para ejecutar", "PID", pcb.PID, "PC", pcb.PC)

	//memoriaURL := fmt.Sprintf("http://%s:%d", utils.GlobalConfig.IPMemoria, utils.GlobalConfig.PuertoMemoria)
	//kernelURL := fmt.Sprintf("http://%s:%d", utils.GlobalConfig.IPKernel, utils.GlobalConfig.PuertoKernel)
	memoriaURL := "http://127.0.0.1:8002"
	kernelURL := "http://127.0.0.1:8001"
	for {

		// 1. Fetch
		instrStr, err := utils.FetchInstruction(pcb.PID, pcb.PC, memoriaURL)

		if err != nil {
			logger.Logger.Error("Error al hacer fetch a Memoria", "error", err)
			http.Error(w, "Error en fetch", http.StatusInternalServerError)
			fmt.Printf("holaaa")
			return
		}

		// 2. Decode
		instr := utils.Decode(instrStr)
		logger.Logger.Info("Instrucción obtenida", "Nombre", instr.Nombre, "Operandos", instr.Operandos)

		// 3. Execute
		utils.Execute(instr, pcb.PID)
		logger.Logger.Info("EXECUTE", "ID_CPU", idCPU, "PID", pcb.PID, "Instruccion", instr.Nombre)

		// 4. Verificar tipo de instrucción y notificar
		fmt.Println(instr.Nombre)
		switch instr.Nombre {
		case "EXIT":
			notificarFinEjecucion(pcb.PID, "EXIT")
			return
		case "I/O", "IO":
			fmt.Printf("entreee io pa")
			notificarFinEjecucion(pcb.PID, "IO")
			// return
		default:
			fmt.Printf("entreee cpu noop pa")
			notificarFinEjecucion(pcb.PID, "NOOP")
			//pcb.PC++

		}
		// 5. CHECK INTERRUPT
		interrumpido, err := utils.CheckInterrupt(pcb.PID, kernelURL)
		if err != nil {
			logger.Logger.Error("Error al verificar interrupción", "error", err)
		}
		if interrumpido {
			logger.Logger.Info("Proceso interrumpido por Kernel", "PID", pcb.PID, "ID_CPU", idCPU)
			notificarFinEjecucion(pcb.PID, "INTERRUPCION")
			return
		}

		// Si no fue interrumpido, avanzar PC
		pcb.PC++
	}
}

func manejarInstruccion(w http.ResponseWriter, r *http.Request) {
	var pcb utils.PCB
	if err := json.NewDecoder(r.Body).Decode(&pcb); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error leyendo el cuerpo", http.StatusBadRequest)
		return
	}

	linea := string(body)
	logger.Logger.Info("Instrucción recibida", "linea", linea)

	instr := utils.Decode(linea)
	utils.Execute(instr, pcb.PID)

	fmt.Fprintln(w, "Instrucción procesada correctamente")
}

// Función principal
func main() {

	//para q cargue su ip y puerto al kernel

	go func() {
		err := utils.HacerHandshakeConKernel("CPU", "127.0.0.1", 8004) // Reemplazá con tu IP y puerto si cambian
		if err != nil {
			logger.Logger.Error("No se pudo hacer handshake con el Kernel", "error", err)
		}
	}()

	if len(os.Args) < 2 {
		log.Fatal("Debe pasar el ID de la CPU como argumento ")
	}
	idCPU := os.Args[1]

	logger.InitLogger("DEBUG")


    // Cargar configuración
	config := utils.CargarConfig("cpu/config.json")

	// Inicializar TLB global
	utils.InitTLB(config.EntradasTLB)
    logger.Logger.Info("TLB inicializada con capacidad de entradas", "Cantidad", config.EntradasTLB)

	// Inicializar Caché de páginas global
	utils.CacheGlobal = utils.NuevaCachePaginas(config.CacheEntradas, config.CacheReemplazo)
	logger.Logger.Info("Caché inicializada", "Entradas", config.CacheEntradas, "Algoritmo", config.CacheReemplazo)


	// Realizar handshake con el Kernel
	handshake := map[string]interface{}{
		"modulo": "CPU",
		"ip":     "127.0.0.1",
		"puerto": 8004,
		"id":     idCPU,
	}
	jsonData, _ := json.Marshal(handshake)
	http.Post("http://localhost:8001/handshake", "application/json", bytes.NewBuffer(jsonData))

	// Asocia las rutas
	http.HandleFunc("/handshake", manejarHandshake)
	http.HandleFunc("/instruccion", manejarInstruccion)
	http.HandleFunc("/exec", manejarExec)

	fmt.Println("CPU escuchando en el puerto 8004...")
	err := http.ListenAndServe(":8004", nil)
	if err != nil {
		log.Fatal("No se pudo iniciar el servidor CPU: ", err)
	}
}
