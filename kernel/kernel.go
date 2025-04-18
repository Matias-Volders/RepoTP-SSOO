package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func hacerHandshake(nombre string, ip string, puerto int) {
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
func manejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy el Kernel ")
}

// Esta es la función principal que se ejecuta al iniciar el programa
func main() {

	hacerHandshake("CPU", "localhost", 8004)
	hacerHandshake("Memoria", "localhost", 8002)
	hacerHandshake("IO", "localhost", 8003)

	// Asocia la URL "/handshake" con la función manejarHandshake
	http.HandleFunc("/handshake", manejarHandshake)
	//curl http://localhost:8001/handshake

	// Imprime en consola que se levantó el servidor
	fmt.Println("Kernel escuchando en el puerto 8001...")

	// Inicia el servidor HTTP en el puerto 8001
	err := http.ListenAndServe(":8001", nil)
	if err != nil {
		log.Fatal("No se pudo iniciar el servidor Kernel: ", err)
	}

}
