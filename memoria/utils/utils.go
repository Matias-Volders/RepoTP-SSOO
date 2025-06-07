// memoria/utils/utils.go
package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"

	//"bytes"
	"github.com/sisoputnfrba/tp-golang/memoria/logger"
)

// Config representa la configuración leída desde config.json
type Config struct {
	PortMemory     int    `json:"puerto_memoria"`
	IPMemory       string `json:"ip_memoria"`
	TamanioMemoria int    `json:"tamanio_de_memoria"`
	PageSize       int    `json:"page_size"`
	ScriptsPath    string `json:"scripts_path"`
	IPKernel       string `json:"ip_kernel"`
	PuertoKernel   int    `json:"puerto_kernel"`
}

var config Config
var InstruccionesPorProceso = make(map[int][]string) // PID -> []instrucciones

// CargarConfig lee el archivo de configuración
func CargarConfig(ruta string) error {
	data, err := os.ReadFile(ruta)
	if err != nil {
		return fmt.Errorf("error al leer el archivo de configuración: %v", err)
	}
	err = json.Unmarshal(data, &config)
	if err != nil {
		return fmt.Errorf("error al decodificar el JSON: %v", err)
	}
	log.Printf("Configuración cargada: %+v\n", config)
	return nil
}

// ProcesoParaMemoria es la estructura recibida por /init
type ProcesoParaMemoria struct {
	PID     int    `json:"pid"`
	Tamanio int    `json:"tamanio"`
	Archivo string `json:"archivo"`
}

// Handler para /handshake
func ManejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy la Memoria")
	log.Println(" Handshake realizado con otro módulo")
}

// Estructura para manejar solicitudes de lectura de memoria
type LecturaMemoria struct {
	Direccion int `json:"direccion"`
	PID       int `json:"pid"`
}

// Handler para /lectura
func HandlerLectura(w http.ResponseWriter, r *http.Request) {
	var pedido LecturaMemoria
	err := json.NewDecoder(r.Body).Decode(&pedido)
	if err != nil {
		http.Error(w, "Error al decodificar el JSON", http.StatusBadRequest)
		return
	}

	//  Log obligatorio: Escritura/Lectura en espacio de usuario
	logger.Logger.Info(
		"Lectura en espacio de usuario",
		slog.Int("PID", pedido.PID),
		slog.Int("Dir.Física", pedido.Direccion),
		slog.Int("Tamaño", 1),
	)
	fmt.Fprintf(w, "Valor leído de dirección %d", pedido.Direccion)
}

// ManejarInit maneja la inicialización de procesos
func ManejarInit(w http.ResponseWriter, r *http.Request) {
	var proceso ProcesoParaMemoria
	if err := json.NewDecoder(r.Body).Decode(&proceso); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	// Verificar espacio suficiente
	if proceso.Tamanio > config.TamanioMemoria {
		log.Printf("No hay suficiente memoria para el proceso PID %d", proceso.PID)
		w.WriteHeader(http.StatusInsufficientStorage)
		json.NewEncoder(w).Encode(map[string]string{
			"error": fmt.Sprintf("No hay suficiente espacio para el proceso PID %d", proceso.PID),
		})
		return
	}

	// Leer el pseudocódigo del proceso
	rutaArchivo := proceso.Archivo
	datos, err := os.ReadFile(rutaArchivo)
	if err != nil {
		http.Error(w, "Error al leer el archivo", http.StatusInternalServerError)
		log.Printf("Error al leer el archivo: %v", err)
		return
	}

	instrucciones := strings.Split(string(datos), "\n")
	InstruccionesPorProceso[proceso.PID] = instrucciones

	// Log obligatorio: Proceso Creado
	logger.Logger.Info(
		"Proceso creado",
		slog.Int("PID", proceso.PID),
		slog.Int("Tamaño", proceso.Tamanio),
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"mensaje":       fmt.Sprintf("Proceso PID %d aceptado", proceso.PID),
		"espacio_libre": config.TamanioMemoria - proceso.Tamanio,
	})
}

// FetchRequest representa una solicitud de instrucción
type FetchRequest struct {
	PID int `json:"pid"`
	PC  int `json:"pc"`
}

// HandlerFetch devuelve una instrucción según PID y PC
func HandlerFetch(w http.ResponseWriter, r *http.Request) {
	var req FetchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	instrucciones, existe := InstruccionesPorProceso[req.PID]
	if !existe || req.PC < 0 || req.PC >= len(instrucciones) {
		http.Error(w, "Instrucción no encontrada", http.StatusNotFound)
		log.Printf("Instrucción no encontrada PID: %d PC: %d", req.PID, req.PC)
		return
	}

	instruccion := instrucciones[req.PC]
	// Log obligatorio: Obtener instrucción
	logger.Logger.Info(
		"Obtener instrucción",
		slog.Int("PID", req.PID),
		slog.Int("PC", req.PC),
		slog.String("Instrucción", instruccion),
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"instruccion": instruccion,
	})
}

/*
	func HacerHandshakeConKernelBloqueante() {
		type intento struct{}
		reintentar := make(chan intento, 1)
		reintentar <- intento{} // Primer intento

		for range reintentar {
			datos := map[string]interface{}{
				"modulo": "Memoria",
				"ip":     config.IPMemory,
				"puerto": config.PortMemory,
			}

			jsonData, err := json.Marshal(datos)
			if err != nil {
				log.Printf("❌ Error serializando handshake: %v", err)
				return
			}

			url := fmt.Sprintf("http://%s:%d/handshake", config.IPKernel, config.PuertoKernel)
			resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
			if err != nil {
				log.Println("Kernel no disponible aún, esperando próximo intento...")
				go func() { reintentar <- intento{} }()
				continue
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				log.Printf("Respuesta no esperada del Kernel: %d", resp.StatusCode)
				go func() { reintentar <- intento{} }()
				continue
			}

			log.Println("Handshake enviado al Kernel correctamente")
			return
		}
	}

*/
