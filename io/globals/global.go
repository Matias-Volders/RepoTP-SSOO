package globals

type Config struct {
	PuertoIO          int    `json:"puerto_io"`
	IPKernel          string `json:"ip_kernel"`
	PuertoKernel      int    `json:"puerto_kernel"`
	LogLevel          string `json:"log_level"`
	NombreDispositivo string `json:"nombre_dispositivo"`
}

// Variable global
var ConfigGlobal *Config

//var logger *log.Logger
