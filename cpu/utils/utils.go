package utils

import (
	"strings"
	"tp-2025-1c-con-fe-se-pasa/cpu/logger"
)

// Representa una instrucción decodificada
type Instruccion struct {
	Nombre    string
	Operandos []string
}

// Transforma un string en una Instruccion estructurada
func Decode(linea string) Instruccion {
	logger.Logger.Debugf("Decodificando línea: %s", linea)
	partes := strings.Fields(linea)
	if len(partes) == 0 {
		return Instruccion{Nombre: "", Operandos: []string{}}
	}
	return Instruccion{
		Nombre:    partes[0],
		Operandos: partes[1:],
	}
}
