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

	jsonData, err := json.Marshal(datos)
	if err != nil {
		log.Fatalf("Error al serializar el handshake: %v", err)
	}
	url := "http://127.0.0.1:8001/handshake"

	fmt.Println("Antes de post de handshake con kernel") //Prueba
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	fmt.Println("Entes defer handshake") //Prueba
	defer resp.Body.Close()
	fmt.Println("Despues defer handshake") //Prueba
	return nil
}

type IORequest struct {
	PID    int `json:"pid"`
	Tiempo int `json:"tiempo"` // duración en segundos
}

func HandleIORequest(w http.ResponseWriter, r *http.Request) {
	var req IORequest
	fmt.Println("Entro a handle io request")                               //Prueba
	fmt.Println("El tiempo que llego a handle io request es:", req.Tiempo) //Prueba
	fmt.Println("El pid que llego a handle io request es:", req.PID)       //Prueba
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Solicitud inválida", http.StatusBadRequest)
		return
	}
	fmt.Println("Paso decoder io request")                                               //Prueba
	fmt.Println("El tiempo que llego a handle io request luego decoder es:", req.Tiempo) //Prueba
	fmt.Println("La pid que llego a handle io request es:", req.PID)                     //Prueba
	go simularOperacionIO(req.PID, req.Tiempo)
	fmt.Println("Paso simular operacion io request") //Prueba
	w.WriteHeader(http.StatusAccepted)
	fmt.Println("Paso write header io request") //Prueba
}

func simularOperacionIO(pid, tiempo int) {
	fmt.Println("Entro simular operacion io ") //Prueba
	log.Printf("Iniciando operación de IO para PID %d durante %d segundos\n", pid, tiempo)
	time.Sleep(time.Duration(tiempo) * time.Second)
	fmt.Println("Desperto") //Prueba
	// Cuando termina, notificamos al Kernel
	err := NotifyKernelFinIO(pid)
	if err != nil {
		log.Printf("Error notificando al Kernel: %v", err)
	} else {
		log.Printf("Se notificó al Kernel la finalización de la operación de IO para PID %d\n", pid)
	}
}

func NotifyKernelFinIO(pid int) error {
	payload := map[string]int{
		"pid": pid,
	}
	body, _ := json.Marshal(payload)

	url := fmt.Sprintf("http://127.0.0.1:%s/io_finalizado", "8001")
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("respuesta inesperada del Kernel: %s", resp.Status)
	}

	return nil
}
