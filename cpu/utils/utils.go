package utils

import (
	"strings"
	"time"

	"github.com/sisoputnfrba/tp-golang/cpu/logger"
)

// Representa una instrucción decodificada
type Instruccion struct {
	Nombre    string
	Operandos []string
}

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

func Execute(instr Instruccion) {
	switch instr.Nombre {
	case "NO_OP":
		logger.Debugf("Ejecutando NO_OP")
		time.Sleep(500 * time.Millisecond) // Simula una operación vacía
	case "I/O":
		logger.Debugf("Ejecutando I/O con parámetro: %s", instr.Operandos[0])
		// Acá simplemente logueamos. En el CP3 deberás hacer la petición real.
	case "EXIT":
		logger.Debugf("Ejecutando EXIT")
		// Acá marcarías la finalización del proceso. Por ahora, solo log.
	default:
		logger.Debugf("Instrucción no reconocida: %s", instr.Operandos[0])
	}
}
