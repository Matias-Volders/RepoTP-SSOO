package utils

type PCB struct {
	PID          int    /// Identificador del proceso
	PC           int    // Program Counter
	EstadoActual string // Estado actual del proceso
	TiempoUsado  string // Tiempo acumulado o usado (para el ck2 no sirve pero para el 3 puede ser util)
	Instrucciones []string // ← este campo es clave
}

// Crea un proceso con los datos necesarios
func CrearPCB(pid int, estado string) PCB {
	return PCB{
		PID:           pid,
		PC:            0,
		EstadoActual:  estado,
		TiempoUsado:   "0", // por ahora string vacía o "0"
		Instrucciones: []string{},
	}
}

// Proceso que se le va a enviar a memoria para que nos responda si puede iniciarlo o lo pone en la cola
type ProcesoParaMemoria struct {
	PID     int `json:"pid"`
	Tamanio int `json:"tamanio"`
}
