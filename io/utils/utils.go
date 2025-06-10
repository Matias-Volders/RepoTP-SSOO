package utils

import (
	"bytes"
	"encoding/json"
	"fmt"

	"log"
	"net/http"
	"os"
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

func HacerHandshakeConKernel(modulo, ip string, puerto int, nombreDispositivo string) error {
	datos := map[string]interface{}{
		"modulo":            modulo,
		"ip":                ip,
		"puerto":            puerto,
		"nombreDispositivo": nombreDispositivo,
	}

	jsonData, _ := json.Marshal(datos)
	url := "http://127.0.0.1:8001/handshake"

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

func CargarConfig(path string) *globals.Config {
	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("❌ No se pudo abrir el archivo de configuración: %v", err)
	}
	defer file.Close()

	var cfg globals.Config
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		log.Fatalf("❌ Error al parsear config.json: %v", err)
	}

	log.Printf("✅ Config cargada: %+v", cfg)
	return &cfg
}
