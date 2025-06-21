package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/sisoputnfrba/tp-golang/cpu/logger"
)

// Representa una instrucción decodificada
type Instruccion struct {
	Nombre    string
	Operandos []string
}

/*
// Transforma un string en una Instruccion estructurada
func Decode(linea string) Instruccion {
	logger.Logger.Debug("Decodificando línea: " + linea)
	partes := strings.Fields(linea)
	if len(partes) == 0 {
		return Instruccion{Nombre: "", Operandos: []string{}}
	}
	return Instruccion{
		Nombre:    partes[0],
		Operandos: partes[1:],
	}
}

//var currentPID = ProcesoActual.PID

func Execute(instr Instruccion, pid int) {
	fmt.Println("Al entrar en Execute, la instrucción es:", instr.Nombre)
	switch instr.Nombre {
	case "NO_OP":
		logger.Debugf("Ejecutando NO_OP")
		time.Sleep(500 * time.Millisecond) // Simula una operación vacía
	case "I/O", "IO":

		//var pcb PCB

		//PCBCPU = &pcb

		fmt.Println("Instru:---------   ", instr.Operandos[0])
		dispositivo := instr.Operandos[0]
		logger.Debugf("Ejecutando I/O con dispositivo: %s", dispositivo)

		// Avisarle al Kernel
		data := map[string]interface{}{
			"pid":         pid,
			"motivo":      "IO",
			"dispositivo": dispositivo,
		}

		fmt.Println("Paso del data", instr.Nombre)
		jsonData, _ := json.Marshal(data)
		//url := fmt.Sprintf("http://%s:%d/cpu_finalizo", globals.ConfigCPU.IPKernel, globals.ConfigCPU.PuertoKernel)
		url := "http://127.0.0.1:8001/cpu_finalizo"
		http.Post(url, "application/json", bytes.NewBuffer(jsonData))

	case "EXIT":
		logger.Debugf("Ejecutando EXIT")
		// Acá marcarías la finalización del proceso. Por ahora, solo log.

		data := map[string]interface{}{
			"pid":    pid,
			"motivo": "EXIT",
		}

		jsonData, _ := json.Marshal(data)
		url := "http://127.0.0.1:8001/cpu_finalizo"
		http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	default:
		logger.Debugf("Instrucción no reconocida: %s", instr.Operandos[0])
	}
}
*/

func Decode(linea string) Instruccion {
	logger.Logger.Debug("Decodificando línea: " + linea)
	partes := strings.Fields(linea)
	if len(partes) == 0 {
		return Instruccion{Nombre: "", Operandos: []string{}}
	}
	return Instruccion{
		Nombre:    partes[0],
		Operandos: partes[1:],
	}
}

func Execute(instr Instruccion, pid int) {
	fmt.Println("Al entrar en Execute, la instrucción es:", instr.Nombre)

	switch instr.Nombre {
	case "NO_OP":
		logger.Debugf("Ejecutando NO_OP")
		time.Sleep(1 * time.Second)

	case "I/O", "IO":
		if len(instr.Operandos) == 0 {
			logger.Debugf("Instrucción IO sin operandos")
			return
		}

		dispositivo := instr.Operandos[0]
		logger.Debugf("Ejecutando I/O con dispositivo: %s", dispositivo)

		data := map[string]interface{}{
			"pid":         pid,
			"motivo":      "IO",
			"dispositivo": dispositivo,
		}
		enviarAlKernel(data)

	case "EXIT":
		logger.Debugf("Ejecutando EXIT")
		data := map[string]interface{}{
			"pid":    pid,
			"motivo": "EXIT",
		}
		enviarAlKernel(data)

	default:
		logger.Debugf("Instrucción no reconocida: %s", instr.Nombre)
	}
}

func enviarAlKernel(data map[string]interface{}) {
	jsonData, _ := json.Marshal(data)
	//url := fmt.Sprintf("http://%s:%d/cpu_finalizo", GlobalConfig.IPKernel, GlobalConfig.PuertoKernel)
	url := "http://127.0.0.1:8001/cpu_finalizo"

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		logger.Debugf("❌ Error al enviar notificación al Kernel: %v", err)
		return
	}
	defer resp.Body.Close()

	logger.Debugf("✅ Notificación enviada al Kernel")
}

type Config struct {
	IPKernel      string `json:"ip_kernel"`
	PuertoKernel  int    `json:"puerto_kernel"`
	IPCPU         string `json:"ip_cpu"`
	PuertoCPU     int    `json:"puerto_cpu"`
	IPMemoria     string `json:"ip_memoria"`
	PuertoMemoria int    `json:"puerto_memoria"`
	EntradasTLB   int    `json:"entradas_tlb"`
}

var GlobalConfig Config

func CargarConfig(ruta string) Config {
	file, err := os.Open(ruta)
	if err != nil {
		log.Fatalf("No se pudo abrir config.json: %v", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&GlobalConfig); err != nil {
		log.Fatalf("Error al parsear config.json: %v", err)
	}

	return GlobalConfig
}

func HacerHandshakeConKernel(modulo string, ip string, puerto int) error {
	datos := map[string]interface{}{
		"modulo": modulo,
		"ip":     ip,
		"puerto": puerto,
	}

	jsonData, err := json.Marshal(datos)
	if err != nil {
		return fmt.Errorf("error serializando handshake: %w", err)
	}

	url := "http://127.0.0.1:8001/handshake" // IP y puerto del Kernel ACORDARSO DE PASARLO BIEN
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("no se pudo contactar al Kernel: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("el Kernel respondió con status: %d", resp.StatusCode)
	}

	log.Println("✅ Handshake con Kernel enviado desde CPU")
	return nil
}

func CheckInterrupt(pid int, kernelURL string) (bool, error) {
	url := fmt.Sprintf("%s/interrumpir?pid=%d", kernelURL, pid)
	resp, err := http.Get(url)
	if err != nil {
		return false, fmt.Errorf("falló la petición al Kernel para interrupción: %w", err)
	}
	defer resp.Body.Close()

	var respuesta struct {
		Interrumpir bool `json:"interrumpir"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&respuesta); err != nil {
		return false, fmt.Errorf("error al decodificar respuesta JSON de interrupción: %w", err)
	}

	return respuesta.Interrumpir, nil
}
