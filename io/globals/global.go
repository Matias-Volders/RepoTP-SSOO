package globals

type Config struct {
	PuertoIO     int    `json:"puerto_io"`
	IpIO         string `json:"ip_io"`
	IPKernel     string `json:"ip_kernel"`
	PuertoKernel int    `json:"puerto_kernel"`
	LogLevel     string `json:"log_level"`
}

// Variable global
var ConfigGlobal *Config
var NombreDispositivo string

//var logger *log.Logger
