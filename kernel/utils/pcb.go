package utils

import (
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"time"
)

type PCB struct {
	PID                int
	PC                 int
	EstadoActual       string
	TiempoUsado        float64
	EstimadoRafaga     float64 `json:"estimado_rafaga"`
	IP                 string
	Puerto             int
	CancelarSuspension chan struct{} `json:"-"`
	
	MetricasContador   map[string]int	// Estado -> cantidad de veces
	MetricasTiempo     map[string]int	// Estado -> tiempo acumulado en ms
	InicioEstado       time.Time

	}

// Crea un proceso con los datos necesarios
func CrearPCB(pid int, estado string) *PCB {
	return &PCB{
		PID:              pid,
		PC:               0,
		EstadoActual:     estado,
		EstimadoRafaga:   globals.ConfigGlobal.InitialEstimate,
		MetricasContador: make(map[string]int),
		MetricasTiempo:   make(map[string]int),
		InicioEstado:     time.Now(),
	}
}


// Proceso que se le va a enviar a memoria para que nos responda si puede iniciarlo o lo pone en la cola
type ProcesoParaMemoria struct {
	PID     int    `json:"pid"`
	Tamanio int    `json:"tamanio"`
	Archivo string `json:"archivo"`
}
