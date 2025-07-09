package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/sisoputnfrba/tp-golang/io/globals"
)

func CargarConfig(path string) *globals.Config {
	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("No se pudo abrir el archivo de configuración: %v", err)
	}
	defer file.Close()

	var cfg globals.Config
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		log.Fatalf("Error al parsear config.json: %v", err)
	}

	log.Printf("Config cargada: %+v", cfg)
	return &cfg
}

func HacerHandshakeConKernel(modulo string, ip string, puerto int, nombredisp string) error {
	datos := map[string]interface{}{
		"modulo":             modulo,
		"ip":                 ip,
		"puerto":             puerto,
		"nombre_dispositivo": nombredisp,
	}

	jsonData, err := json.Marshal(datos)
	if err != nil {
		log.Fatalf("Error al serializar el handshake: %v", err)
	}
	url := "http://127.0.0.1:8001/handshake"

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

type IORequest struct {
	PID    int `json:"pid"`
	Tiempo int `json:"tiempo"` // duración en segundos
}

/*
	func HandleIORequest(w http.ResponseWriter, r *http.Request) {
		var req IORequest
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "Solicitud inválida", http.StatusBadRequest)
			return
		}
		go simularOperacionIO(req.PID, req.Tiempo)
		w.WriteHeader(http.StatusAccepted)
	}

	func simularOperacionIO(pid, tiempo int) {
		log.Printf("Iniciando operación de IO para PID %d durante %d segundos\n", pid, tiempo)
		time.Sleep(time.Duration(tiempo) * time.Second)
		// Cuando termina, notificamos al Kernel
		err := NotifyKernelFinIO(pid)
		if err != nil {
			log.Printf("Error notificando al Kernel: %v", err)
		} else {
			log.Printf("Se notificó al Kernel la finalización de la operación de IO para PID %d\n", pid)
		}
	}


*/

func NotificarFinIO(pid int, dispositivo string) {
	body := map[string]interface{}{
		"pid": pid,
		"io":  dispositivo,
	}
	jsonData, _ := json.Marshal(body)
	resp, err := http.Post("http://localhost:8001/io_finalizado", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Error notificando al Kernel: %v", err)
	} else {
		defer resp.Body.Close()
		log.Printf("📤 Notificación enviada al Kernel para PID %d (IO: %s)", pid, dispositivo)
	}
}

func EsperarSenales(nombre string) {
	fmt.Print("ENtre al sign1")
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	fmt.Print("ENtre al sign222222")
	sig := <-sigs

	log.Printf("Señal recibida: %s. Notificando al Kernel y cerrando IO...", sig)
	Logger.Info(fmt.Sprintf("Señal recibida: %s. Notificando al Kernel y cerrando IO...", sig))
	log.Printf("📤 Enviando cierre del dispositivo IO [%s] al Kernel...", nombre) // ✅ Agregado

	data := map[string]string{"modulo": nombre}
	jsonData, _ := json.Marshal(data)
	url := "http://127.0.0.1:8001/io_finalizo"

	http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	os.Exit(0)
}
