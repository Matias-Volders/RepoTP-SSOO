package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

// -----------------------------------------------------------------------------
// Funciónes para los handshakes
// -----------------------------------------------------------------------------

// Función para hacer Handshake con otros módulos
func HacerHandshake(nombre string, ip string, puerto int) {
	url := fmt.Sprintf("http://%s:%d/handshake", ip, puerto)

	resp, err := http.Get(url)
	if err != nil {
		log.Printf("❌ Error al conectar con %s (%s): %v\n", nombre, url, err)
		return
	}
	defer resp.Body.Close()

	cuerpo, _ := io.ReadAll(resp.Body)
	log.Printf("🤝 Handshake con %s: %s\n", nombre, string(cuerpo))
}


// Esta función se va a ejecutar cuando alguien haga una solicitud a /handshake y va a responder "soy el kernel"
func ManejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy el Kernel")
}

// -----------------------------------------------------------------------------
// Función que manda un proceso a Memoria para que lo cree si se puede
// -----------------------------------------------------------------------------

func EnviarProcesoAMemoria(pid int, tamanio int) {
	// Creamos una estructura con los datos que espera Memoria (pid y tamaño)
	proceso := ProcesoParaMemoria{
		PID:     pid,
		Tamanio: tamanio,
	}

	// Convertimos esa estructura a JSON para poder enviarla por HTTP
	jsonData, err := json.Marshal(proceso)
	if err != nil {
		log.Println("❌ Error al convertir el proceso a JSON:", err)
		return
	}

	// URL del endpoint /init de Memoria
	url := "http://localhost:8002/init"

	// Creamos el POST con el JSON en el cuerpo, especificando tipo "application/json"
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println("❌ Error al enviar el proceso a Memoria:", err)
		return
	}
	defer resp.Body.Close()

	// Si todo salió bien, mostramos el código de respuesta
	log.Println("✅ Proceso enviado a Memoria. Código HTTP:", resp.StatusCode)
}

// -----------------------------------------------------------------------------
// Funciones de la cola de procesos
// -----------------------------------------------------------------------------

var ColaNew []PCB
var ColaReady []PCB
