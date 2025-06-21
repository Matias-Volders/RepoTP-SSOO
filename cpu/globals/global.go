package globals

type Config struct {
	IPMemoria     string `json:"ip_memoria"`
	PuertoMemoria int    `json:"puerto_memoria"`
	PuertoCPU     int    `json:"puerto_cpu"`
	IpCPU         int    `json:"ip_cpu"`
	IPKernel      string `json:"ip_kernel"`
	PuertoKernel  int    `json:"puerto_kernel"`
}

/*
type PCB struct {
	PID          int    `json:"pid"`
	PC           int    `json:"pc"`
	EstadoActual string `json:"estado"`
	TiempoUsado  string `json:"tiempo_usado"`
}

var PCBCPU *PCB
*/
// Variable global
var ConfigCPU *Config
