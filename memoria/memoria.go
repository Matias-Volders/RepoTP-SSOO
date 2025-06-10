package main

import (
	"fmt"
	"log"
	"net/http"

	//"time"

	"github.com/sisoputnfrba/tp-golang/cpu/logger"
	"github.com/sisoputnfrba/tp-golang/memoria/utils"
)

func main() {
	// Cargar configuración
	err := utils.CargarConfig("memoria/config.json")
	if err != nil {
		log.Fatalf("Error al cargar configuración: %v", err)
	}

	// Iniciar logger
	logger.InitLogger("DEBUG")

	/*
		time.Sleep(10 * time.Second) //momentaneo. estoy haciendo pruebas

		go func() {
			utils.HacerHandshakeConKernelBloqueante()
		}()
	*/
	// Inicializar Memoria principal
	utils.EspacioUsuario = make([]byte, utils.GetConfig().TamanioMemoria)
	fmt.Printf("Memoria principal inicializada con %d bytes\n", utils.GetConfig().TamanioMemoria)

	log.Println(" Memoria escuchando en puerto 8002...")

	// Registrar endpoints
	http.HandleFunc("/init", utils.ManejarInit)
	http.HandleFunc("/fetch", utils.HandlerFetch)
	http.HandleFunc("/handshake", utils.ManejarHandshake)
	http.HandleFunc("/lectura", utils.HandlerLectura)
	http.HandleFunc("/escritura", utils.HandlerEscritura)
	http.HandleFunc("/finalizar", utils.HandlerFinalizar)
	http.HandleFunc("/suspender", utils.HandlerSuspender)
	http.HandleFunc("/restaurar", utils.HandlerRestaurar)
	http.HandleFunc("/dump", utils.HandlerDump)
	// Iniciar servidor HTTP
	fmt.Println("Memoria escuchando en puerto 8002...")
	err = http.ListenAndServe(":8002", nil)
	if err != nil {
		log.Printf("No se pudo iniciar el servidor: %v", err)
		log.Fatal("No se pudo iniciar el servidor Memoria:", err)
	}
}
