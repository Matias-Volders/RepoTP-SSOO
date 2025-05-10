package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	//"log"
	"net/http"
	//Seria para la funcion cargarConfig y para el innitLogger
	//"os"
	"time"
	"github.com/sisoputnfrba/tp-golang/io/globals"

)

// Handler /io
func ManejarIO(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		PID    int `json: "pid"`
		Tiempo int `json:"tiempo"`
	}

	err := json.NewDecoder(r.Body).Decode(&pedido)
	if err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		//logger.Printf(":x: Error al decodificar JSON: %v\n", err)
		return
	}

	//logger.Printf(":hourglass_flowing_sand: Recibido proceso PID %d con tiempo %d\n", pedido.PID, pedido.Tiempo)

	// Simular I/O en goroutine
	go func(pid int, duracion int) {
		time.Sleep(time.Duration(duracion) * time.Second)
		NotificarFinIO(pid)
	}(pedido.PID, pedido.Tiempo)

	fmt.Fprintln(w, "Proceso en I/O")
}

// Función para avisar al Kernel
func NotificarFinIO(pid int) {
	url := fmt.Sprintf("http://%s:%d/io_finalizado", globals.ConfigGlobal.IPKernel, globals.ConfigGlobal.PuertoKernel)

	body := map[string]int{"pid": pid}
	jsonData, _ := json.Marshal(body)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		//logger.Printf(":x: Error al notificar al Kernel: %v\n", err)
		return
	}
	defer resp.Body.Close()

	//logger.Printf(":white_check_mark: Notificado Kernel: Proceso PID %d finalizó I/O\n", pid)
}