package globals

type Config struct {
	IPMemoria     string `json:"ip_memoria"`
	PuertoMemoria int    `json:"puerto_memoria"`
	PuertoCPU     int    `json:"puerto_cpu"`
	IPCKernel     string `json:"ip_kernel"`
	PuertoKernel  int    `json:"puerto_kernel"`
}

// Variable global
var configcpu *Config
