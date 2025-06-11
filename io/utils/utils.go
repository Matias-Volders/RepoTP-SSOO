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

func NotificarFinIO(pid int) {
	url := fmt.Sprintf("http://%s:%d/io_finalizado", globals.ConfigGlobal.IPKernel, globals.ConfigGlobal.PuertoKernel)

	body := map[string]int{"pid": pid}
	jsonData, _ := json.Marshal(body)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("❌ Error al notificar fin de IO para PID %d: %v", pid, err)
		return
	}
	defer resp.Body.Close()

	log.Printf("Notificado al Kernel que PID %d finalizó IO", pid)
}

// Handler /io
func ManejarIO(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		PID    int `json:"pid"`
		Tiempo int `json:"tiempo"` // en segundos
	}

	err := json.NewDecoder(r.Body).Decode(&pedido)
	if err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		log.Println("❌ Error al decodificar pedido de IO:", err)
		return
	}

	log.Printf("Proceso PID %d llegó a IO, durará %d segundos", pedido.PID, pedido.Tiempo)

	// Simular operación I/O en otra goroutine
	go func(pid int, duracion int) {
		time.Sleep(time.Duration(duracion) * time.Second)
		NotificarFinIO(pid)
	}(pedido.PID, pedido.Tiempo)

	fmt.Fprintln(w, "IO iniciado para proceso")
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

func HacerHandshakeConKernel(modulo, ip string, puerto int) error {
	datos := map[string]interface{}{
		"modulo": modulo,
		"ip":     ip,
		"puerto": puerto,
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
