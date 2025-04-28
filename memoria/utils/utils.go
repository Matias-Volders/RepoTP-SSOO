package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/kernel/utils"
)

// Estructura para representar el archivo de configuración
type Config struct {
	PortMemory       int    `json:"puerto_memoria"`
	IPMemory         string `json:"ip_memoria"`
	TamanioDeMemoria int    `json:"tamanio_de_memoria"`
	PageSize         int    `json:"page_size"`
	EntriesPerPage   int    `json:"entries_per_page"`
	NumberOfLevels   int    `json:"number_of_levels"`
	MemoryDelay      int    `json:"memory_delay"`
	SwapfilePath     string `json:"swapfile_path"`
	SwapDelay        int    `json:"swap_delay"`
	LogLevel         string `json:"log_level"`
	DumpPath         string `json:"dump_path"`
}

// Variables globales
var config Config

// Función para cargar el archivo de configuración
func CargarConfiguracion(configPath string) error {
	data, err := os.ReadFile(configPath) // Reemplazo de ioutil.ReadFile
	if err != nil {
		return fmt.Errorf("error al leer el archivo de configuración: %v", err)
	}

	err = json.Unmarshal(data, &config)
	if err != nil {
		return fmt.Errorf("error al decodificar el archivo de configuración: %v", err)
	}

	log.Println(" Configuración cargada:", config)
	return nil
}

// Estructura para manejar solicitudes de lectura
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

	// Simular lectura de memoria
	log.Printf("📖 Lectura solicitada de PID %d en dirección %d\n", pedido.PID, pedido.Direccion)
	fmt.Fprintf(w, "Valor leído de dirección %d", pedido.Direccion)
}

// Handler para /handshake
func ManejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy la Memoria")
	log.Println(" Handshake realizado con otro módulo")
}

// Handler para /init
func ManejarInit(respuesta http.ResponseWriter, solicitud *http.Request) {
	// Leer el cuerpo de la solicitud
	cuerpo, err := io.ReadAll(solicitud.Body) // Reemplazo de ioutil.ReadAll
	if err != nil {
		http.Error(respuesta, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}
	defer solicitud.Body.Close() // Cerrar el cuerpo

	// Decodificar el JSON en la estructura ProcesoParaMemoria
	var proceso utils.ProcesoParaMemoria
	err = json.Unmarshal(cuerpo, &proceso)
	if err != nil {
		http.Error(respuesta, "Error al decodificar el JSON", http.StatusBadRequest)
		return
	}

	// Verificar si hay suficiente espacio libre
	if proceso.Tamanio > config.TamanioDeMemoria {
		respuesta.WriteHeader(http.StatusInsufficientStorage)
		json.NewEncoder(respuesta).Encode(map[string]string{
			"error": fmt.Sprintf("No hay suficiente espacio para el proceso PID %d", proceso.PID),
		})
		log.Printf(" No hay suficiente espacio para el proceso PID %d", proceso.PID)
		return
	}

	// Aceptar el proceso
	respuesta.WriteHeader(http.StatusOK)
	json.NewEncoder(respuesta).Encode(map[string]interface{}{
		"mensaje":       fmt.Sprintf("Proceso PID %d aceptado", proceso.PID),
		"espacio_libre": config.TamanioDeMemoria,
	})
	log.Printf(" Proceso PID %d aceptado. Espacio libre: %d bytes", proceso.PID, config.TamanioDeMemoria)
}
