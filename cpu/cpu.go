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

	logger.Logger.Info("Recibí proceso para ejecutar", "PID", pcb.PID)

	// Simulás una ejecución básica, como por ejemplo NOOP
	instr := utils.Instruccion{Nombre: "NO_OP"}
	utils.Execute(instr)

	// Notificás al Kernel que el proceso terminó (motivo fijo por ahora)
	notificarFinEjecucion(pcb.PID, "NOOP")

	w.WriteHeader(http.StatusOK)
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

	// Asocia la URL "/handshake" con la función manejarHandshake
	http.HandleFunc("/handshake", manejarHandshake)
	http.HandleFunc("/instruccion", manejarInstruccion)
	http.HandleFunc("/exec", manejarExec)

	// Imprime en consola que se levantó el servidor
	fmt.Println("CPU escuchando en el puerto 8004...")

	// Inicia el servidor HTTP en el puerto 8004
	err := http.ListenAndServe(":8004", nil)
	if err != nil {
		log.Fatal("No se pudo iniciar el servidor CPU: ", err)
	}
	// Inicializa el logger
	logger.InitLogger("DEBUG") // o "INFO"
	logger.Logger.Info(" CPU iniciada correctamente")

	//Prueba de decodificacion
	lineas := []string{
		"NO_OP",
		"I/O 5",
		"READ 0x01",
		"WRITE 0x02",
		"COPY 0x03 0x04",
	}

	for _, linea := range lineas {
		instr := utils.Decode(linea)
		fmt.Printf("Instrucción: %s, Operandos: %v\n", instr.Nombre, instr.Operandos)
	}

	//prueba de execute
	for _, linea := range lineas {
		instr := utils.Decode(linea)
		fmt.Printf("Instrucción: %s, Operandos: %v\n", instr.Nombre, instr.Operandos)
		utils.Execute(instr)
	}
}
