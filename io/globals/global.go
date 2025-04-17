package globals

type Config struct {
	PuertoIO      int    `json:"puerto_io"`
	IPKernel      string `json:"ip_kernel"`
	PuertoKernel  int    `json:"puerto_kernel"`
}

// Variable global
var configio *Config
