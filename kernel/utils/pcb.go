package utils

import "github.com/sisoputnfrba/tp-golang/kernel/globals"

type PCB struct {
	PID            int
	PC             int
	EstadoActual   string
	TiempoUsado    float64 // Tiempo acumulado o usado (para el ck2 no sirve pero para el 3 puede ser util)
	EstimadoRafaga float64 `json:"estimado_rafaga"` // nuevo campo para SJF
	IP             string
	Puerto         int
}

// Crea un proceso con los datos necesarios
func CrearPCB(pid int, estado string) *PCB {
	return &PCB{
		PID:            pid,
		PC:             0,
		EstadoActual:   estado,
		EstimadoRafaga: globals.ConfigGlobal.InitialEstimate,
	}
}

// Proceso que se le va a enviar a memoria para que nos responda si puede iniciarlo o lo pone en la cola
type ProcesoParaMemoria struct {
	PID     int    `json:"pid"`
	Tamanio int    `json:"tamanio"`
	Archivo string `json:"archivo"`
}
