// memoria/utils/utils.go
package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

// Config representa la configuración leída desde config.json
type Config struct {
	PortMemory     int    `json:"puerto_memoria"`
	IPMemory       string `json:"ip_memoria"`
	TamanioMemoria int    `json:"tamanio_de_memoria"`
	PageSize       int    `json:"page_size"`
	ScriptsPath    string `json:"scripts_path"`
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
	log.Printf("✅ Configuración cargada: %+v\n", config)
	return nil
}

// ProcesoParaMemoria es la estructura recibida por /init
type ProcesoParaMemoria struct {
	PID     int    `json:"pid"`
	Tamanio int    `json:"tamanio"`
	Archivo string `json:"archivo"`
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
		log.Printf("❌ No hay suficiente memoria para el proceso PID %d", proceso.PID)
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
		log.Printf("❌ Error al leer el archivo: %v", err)
		return
	}

	instrucciones := strings.Split(string(datos), "\n")
	InstruccionesPorProceso[proceso.PID] = instrucciones

	log.Printf("✅ Proceso aceptado PID: %d - Líneas: %d", proceso.PID, len(instrucciones))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"mensaje": "Proceso aceptado",
		"pid":     proceso.PID,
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
		log.Printf("❌ Instrucción no encontrada PID: %d PC: %d", req.PID, req.PC)
		return
	}

	instruccion := instrucciones[req.PC]
	log.Printf("FETCH - PID: %d PC: %d -> %s", req.PID, req.PC, instruccion)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"instruccion": instruccion,
	})
}
