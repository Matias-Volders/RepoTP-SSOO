package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/logger"
	"github.com/sisoputnfrba/tp-golang/cpu/utils"
)

// Esta función maneja solicitudes en /handshake
func manejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy la CPU ")
}

func notificarFinEjecucion(pid int, motivo string) {
	url := "http://localhost:8001/cpu_finalizo"
	body := map[string]interface{}{
		"pid":    pid,
		"motivo": motivo,
	}
	jsonData, _ := json.Marshal(body)
	http.Post(url, "application/json", bytes.NewBuffer(jsonData))
}

func manejarExec(w http.ResponseWriter, r *http.Request) {
	var pcb utils.PCB
	if err := json.NewDecoder(r.Body).Decode(&pcb); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	logger.Logger.Info("Recibí proceso para ejecutar", "PID", pcb.PID, "PC", pcb.PC)

	memoriaURL := "http://127.0.0.1:8002" // O usá config si ya lo tenés cargado

	for {
		// 1. Fetch
		instrStr, err := utils.FetchInstruction(pcb.PID, pcb.PC, memoriaURL)
		if err != nil {
			logger.Logger.Error("Error al hacer fetch a Memoria", "error", err)
			http.Error(w, "Error en fetch", http.StatusInternalServerError)
			return
		}

		// 2. Decode
		instr := utils.Decode(instrStr)
		logger.Logger.Info("Instrucción obtenida", "Nombre", instr.Nombre, "Operandos", instr.Operandos)

		// 3. Execute
		utils.Execute(instr)

		// 4. Verificar tipo de instrucción y notificar
		switch instr.Nombre {
		case "EXIT":
			notificarFinEjecucion(pcb.PID, "EXIT")
			return
		case "I/O":
			notificarFinEjecucion(pcb.PID, "IO")
			return
		default:
			notificarFinEjecucion(pcb.PID, "NOOP")
			pcb.PC++
		}
	}
}

func manejarInstruccion(w http.ResponseWriter, r *http.Request) {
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
	utils.Execute(instr)

	fmt.Fprintln(w, "Instrucción procesada correctamente")
}

// Función principal
func main() {
	logger.InitLogger("DEBUG")

	// Realizar handshake con el Kernel
	handshake := map[string]interface{}{
		"modulo": "CPU",
		"ip":     "127.0.0.1",
		"puerto": 8004,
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
