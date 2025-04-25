package utils

type PCB struct {
	PID int    ///Identificador del proceso
	PC  int    //Program Counter
	ME  string //metricas de estado (estado actual)
	MT  string //metricas de tiempo (para el ck2 no sirve pero para el 3 puede ser util)
}

// Crea un proceso con los datos necesarios
func CrearPCB(pid int, estado string) PCB {
	return PCB{
		PID: pid,
		PC:  0,
		ME:  estado,
	}
}

// Proceso que se le va a enviar a memoria para que nos responda si puede iniciarlo o lo pone en la cola
type ProcesoParaMemoria struct {
	PID     int `json:"pid"`
	Tamanio int `json:"tamanio"`
}
