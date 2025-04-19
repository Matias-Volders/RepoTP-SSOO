package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type LecturaMemoria struct {
	Direccion int
	PID       int
}

func hacerHandshake(nombre string, ip string, puerto int) {
	url := fmt.Sprintf("http://%s:%d/handshake", ip, puerto)

	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Error al conectar con %s (%s): %v\n", nombre, url, err)
		return
	}
	defer resp.Body.Close()

	cuerpo, _ := io.ReadAll(resp.Body)
	log.Printf("Handshake con %s: %s\n", nombre, string(cuerpo))
}

func manejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy el Kernel")
}

// ---- FUNCIONES DE ENVÍO A MEMORIA ----
func enviarA_Memoria(endpoint string, datos interface{}) error {
	url := "http://localhost:8002/" + endpoint
	jsonData, err := json.Marshal(datos)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respuesta, _ := io.ReadAll(resp.Body)
	log.Printf("Respuesta de Memoria: %s", respuesta)
	return nil
}

func pedirLectura(pid int, direccion int) {
	pedido := LecturaMemoria{Direccion: direccion, PID: pid}
	err := enviarA_Memoria("lectura", pedido)
	if err != nil {
		log.Println("Error al enviar lectura a Memoria:", err)
	}
}

func main() {
	hacerHandshake("CPU", "localhost", 8004)
	hacerHandshake("Memoria", "localhost", 8002)
	hacerHandshake("IO", "localhost", 8003)

	http.HandleFunc("/handshake", manejarHandshake)

	// ENVIAR LECTURA A MEMORIA
	pedirLectura(1, 2048)

	fmt.Println("Kernel escuchando en el puerto 8001...")
	err := http.ListenAndServe(":8001", nil)
	if err != nil {
		log.Fatal("No se pudo iniciar el servidor Kernel: ", err)
	}
}

