package globals

type Config struct {
	IPMemoria     string `json:"ip_memoria"`
	PuertoMemoria int    `json:"puerto_memoria"`

	PuertoKernel int    `json:"puerto_kernel"`
	LogLevel     string `json:"log_level"`
}

var ConfigGlobal Config
var MemoriaListo = make(chan struct{}) //canal para desbloquear el proceso inicial
var IPCPU string
var PuertoCPU int
var IPIO string
var PuertoIO int

type DispositivoIO struct {
	IP     string
	Puerto int
}

var IOSRegistrados = make(map[string]DispositivoIO)
