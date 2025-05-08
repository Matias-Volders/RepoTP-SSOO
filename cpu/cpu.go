package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/logger"
	"github.com/sisoputnfrba/tp-golang/cpu/utils"
)

// Esta función maneja solicitudes en /handshake
func manejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy la CPU ")
}

// Función principal
func main() {
	// Asocia la URL "/handshake" con la función manejarHandshake
	http.HandleFunc("/handshake", manejarHandshake)

	// Imprime en consola que se levantó el servidor
	fmt.Println("CPU escuchando en el puerto 8004...")

	// Inicia el servidor HTTP en el puerto 8004
	err := http.ListenAndServe(":8004", nil)
	if err != nil {
		log.Fatal("No se pudo iniciar el servidor CPU: ", err)
	}
	// Inicializa el logger
	logger.InitLogger("DEBUG") // o "INFO"
	logger.Logger.Info(" CPU iniciada correctamente")

	//Prueba de decodificacion
	lineas := []string{
		"NO_OP",
		"I/O 5",
		"READ 0x01",
		"WRITE 0x02",
		"COPY 0x03 0x04",
	}

	for _, linea := range lineas {
		instr := utils.Decode(linea)
		fmt.Printf("Instrucción: %s, Operandos: %v\n", instr.Nombre, instr.Operandos)
	}
	//prueba de execute
	for _, linea := range lineas {
		instr := utils.Decode(linea)
		fmt.Printf("Instrucción: %s, Operandos: %v\n", instr.Nombre, instr.Operandos)
		utils.Execute(instr)
	}
}
