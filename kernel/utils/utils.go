package utils

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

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

// Función para manejar Handshake recibido
func ManejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy el Kernel")
}
