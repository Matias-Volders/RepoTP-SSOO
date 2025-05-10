package utils

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/globals"
)

// -----------------------------------------------------------------------------
// Crear proceso inicial cuando arranca el Kernel
// -----------------------------------------------------------------------------

func CrearProcesoInicial(args []string) {
	if len(args) < 3 {
		log.Fatal("Se requieren al menos 2 argumentos: [archivo_pseudocodigo] [tamanio_proceso]")
	}

	archivo := args[1] // Por ahora no se usa, pero lo guardamos para futuro
	tamanio, err := strconv.Atoi(args[2])
	if err != nil {
		log.Fatalf("El tamaño del proceso debe ser un número entero. Recibido: %s", args[2])
	}

	// Crear proceso con PID 1 y estado NEW
	proceso := CrearPCB(1, "NEW")
	ColaNew = append(ColaNew, proceso)
	CanalReady <- struct{}{}
	log.Printf("Proceso inicial agregado a Cola NEW: %+v (Archivo: %s, Tamaño: %d)\n", proceso, archivo, tamanio)

	// Enviarlo a Memoria
	EnviarProcesoAMemoria(proceso.PID, tamanio)
}

// -----------------------------------------------------------------------------
// Funciónes para los handshakes
// -----------------------------------------------------------------------------

// Función para hacer Handshake con otros módulos
func HacerHandshake(nombre string, ip string, puerto int) {
	url := fmt.Sprintf("http://%s:%d/handshake", ip, puerto)

	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Error al conectar con %s (%s): %v\n", nombre, url, err)
		return
	}
	defer resp.Body.Close()

	cuerpo, _ := io.ReadAll(resp.Body)
	log.Printf("Handshake con %s: %s\n", nombre, string(cuerpo))
}

// Esta función se va a ejecutar cuando alguien haga una solicitud a /handshake y va a responder "soy el kernel"
func ManejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy el Kernel")
}

// -----------------------------------------------------------------------------
// Función que manda un proceso a Memoria para que lo cree si se puede
// -----------------------------------------------------------------------------

func EnviarProcesoAMemoria(pid int, tamanio int) {
	// Creamos una estructura con los datos que espera Memoria (pid y tamaño)
	proceso := ProcesoParaMemoria{
		PID:     pid,
		Tamanio: tamanio,
	}

	// Convertimos esa estructura a JSON para poder enviarla por HTTP
	jsonData, err := json.Marshal(proceso)
	if err != nil {
		log.Println("Error al convertir el proceso a JSON:", err)
		return
	}

	// URL del endpoint /init de Memoria

	//url := "http://localhost:8002/init"  (a borrar)
	url := fmt.Sprintf("http://%s:%d/init", globals.ConfigGlobal.IPMemoria, globals.ConfigGlobal.PuertoMemoria)

	// Creamos el POST con el JSON en el cuerpo, especificando tipo "application/json"
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println("Error al enviar el proceso a Memoria:", err)
		return
	}
	defer resp.Body.Close()

	// Si todo salió bien, mostramos el código de respuesta
	log.Println("Proceso enviado a Memoria. Código HTTP:", resp.StatusCode)
}

// -----------------------------------------------------------------------------
// Funciones de la cola de procesos
// -----------------------------------------------------------------------------

var ColaNew []PCB
var ColaReady []PCB
var ColaBlocked []PCB
var CanalReady = make(chan struct{}, 100) // buffer con capacidad 100

// -----------------------------------------------------------------------------
// Planificador de Largo Plazo: mueve procesos de NEW a READY automáticamente
// -----------------------------------------------------------------------------

func PlanificadorLargoPlazo() {
	for {
		// Verificamos si hay procesos en la cola NEW
		if len(ColaNew) > 0 {
			// Tomamos el primer proceso de la cola NEW
			proceso := ColaNew[0]

			// Sacamos el proceso de la cola NEW
			ColaNew = ColaNew[1:]

			// Cambiamos su estado a READY
			proceso.EstadoActual = "READY"

			// Agregamos el proceso a la cola READY
			ColaReady = append(ColaReady, proceso)
			CanalReady <- struct{}{}

			// Mostramos en consola que hicimos el movimiento
			fmt.Printf("➡Planificador: Proceso PID %d movido de NEW a READY\n", proceso.PID)
		}

		// Dormimos 1 segundo antes de volver a revisar
		time.Sleep(1 * time.Second)
	}
}

// -----------------------------------------------------------------------------
// Planificador de corto  Plazo: kernel le pasa un proceso a CPU para que empiece a ejecutarlo.
// -----------------------------------------------------------------------------

func DespacharProcesoACPU(pcb PCB) bool {
	jsonData, err := json.Marshal(pcb)
	if err != nil {
		log.Println("Error serializando PCB:", err)
		return false
	}

	//url := "http://localhost:8004/exec"   (a borrar)
	// Puerto de la CPU
	url := fmt.Sprintf("http://%s:%d/exec", globals.ConfigGlobal.IPCPU, globals.ConfigGlobal.PuertoCPU)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println("Error enviando proceso a CPU:", err)
		return false
	}
	defer resp.Body.Close()

	log.Printf("Proceso PID %d despachado a CPU", pcb.PID)
	return true
}

func PlanificadorCortoPlazo() {
	for {
		// Esperamos señal de que hay algo en READY
		<-CanalReady

		// Procesamos si hay algo (puede no haber si fue falso positivo)
		if len(ColaReady) > 0 {
			// Tomamos el primer proceso READY
			proceso := ColaReady[0]
			ColaReady = ColaReady[1:]

			// Intentamos despacharlo a la CPU
			if DespacharProcesoACPU(proceso) {
				// Cambiamos su estado a RUNNING
				proceso.EstadoActual = "RUNNING"
				fmt.Printf("Planificador: Proceso PID %d está ahora en RUNNING\n", proceso.PID)
			} else {
				// Si falló, lo devolvemos al principio y reenviamos señal
				ColaReady = append([]PCB{proceso}, ColaReady...)
				CanalReady <- struct{}{}
				fmt.Printf("No se pudo despachar el proceso PID %d, vuelve a READY\n", proceso.PID)
			}
		}
	}
}

// -----------------------------------------------------------------------------
// running-->blocked
// -----------------------------------------------------------------------------

func EnviarIO(pid int, tiempo int) {
	pedido := struct {
		PID    int `json:"pid"`
		Tiempo int `json:"tiempo"`
	}{
		PID:    pid,
		Tiempo: tiempo,
	}

	jsonData, _ := json.Marshal(pedido)

	//(a borrar)
	//resp, err := http.Post("http://localhost:8003/io", "application/json", bytes.NewBuffer(jsonData))

	url := fmt.Sprintf("http://%s:%d/io", globals.ConfigGlobal.IPIO, globals.ConfigGlobal.PuertoIO)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))

	if err != nil {
		log.Println("Error al enviar IO:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	log.Printf("Respuesta de IO: %s", string(body))
}

func BloquearProceso(pcb PCB) {
	pcb.EstadoActual = "BLOCKED"
	ColaBlocked = append(ColaBlocked, pcb)
	log.Printf("Proceso PID %d bloqueado por IO", pcb.PID)
}

// Handler para recibir la respuesta de IO cuando termina un proceso bloqueado

func IoFinalizadoHandler(w http.ResponseWriter, r *http.Request) {
	var data struct {
		PID int `json:"pid"`
	}
	_ = json.NewDecoder(r.Body).Decode(&data)

	// Buscar proceso en BLOCKED y pasarlo a READY
	for i, pcb := range ColaBlocked {
		if pcb.PID == data.PID {
			ColaBlocked = append(ColaBlocked[:i], ColaBlocked[i+1:]...)
			pcb.EstadoActual = "READY"
			ColaReady = append(ColaReady, pcb)
			CanalReady <- struct{}{}
			log.Printf("Proceso PID %d desbloqueado y movido a READY", data.PID)
			break
		}
	}
}

// -----------------------------------------------------------------------------
// Estructura y función para leer config.json
// -----------------------------------------------------------------------------

func LeerConfig(path string) globals.Config {
	data, err := os.ReadFile(path)
	if err != nil {
		panic("No se pudo leer el archivo de configuración: " + err.Error())
	}

	var config globals.Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		panic("Error al parsear config.json: " + err.Error())
	}

	return config
}

func CargarConfig(ruta string) globals.Config {
	var config globals.Config
	archivo, err := os.Open(ruta)
	if err != nil {
		log.Fatalf("No se pudo abrir el archivo de configuración: %v", err)
	}
	defer archivo.Close()

	bytes, err := ioutil.ReadAll(archivo)
	if err != nil {
		log.Fatalf("No se pudo leer el archivo de configuración: %v", err)
	}

	err = json.Unmarshal(bytes, &config)
	if err != nil {
		log.Fatalf("No se pudo parsear el archivo de configuración: %v", err)
	}

	return config
}

/*
func ConstruirDirecciones(cfg globals.Config) map[string]string {
	return map[string]string{
		"memoria": fmt.Sprintf("%s:%d", cfg.IPMemoria, cfg.PuertoMemoria),
		"cpu":     fmt.Sprintf("%s:%d", cfg.IPCPU, cfg.PuertoCPU),
		"io":      fmt.Sprintf("%s:%d", cfg.IPIO, cfg.PuertoIO),
		"kernel":  fmt.Sprintf(":%d", cfg.PuertoKernel), // Si kernel solo escucha
	}
}
*/

// --------------------------------------------------------------------------------------------------------
// Ejecucion de un archivo de texto con instrucciones
// --------------------------------------------------------------------------------------------------------
func eliminarDeColas(pid int) {
	// Cola NEW
	for i, p := range ColaNew {
		if p.PID == pid {
			ColaNew = append(ColaNew[:i], ColaNew[i+1:]...)
			break
		}
	}
	// Cola READY
	for i, p := range ColaReady {
		if p.PID == pid {
			ColaReady = append(ColaReady[:i], ColaReady[i+1:]...)
			break
		}
	}
	// Cola BLOCKED
	for i, p := range ColaBlocked {
		if p.PID == pid {
			ColaBlocked = append(ColaBlocked[:i], ColaBlocked[i+1:]...)
			break
		}
	}
}

var contadorPID = 2

func GenerarNuevoPID() int {
	pid := contadorPID
	contadorPID++
	return pid
}

func IniciarProcesoDesdeArchivo(path string) {
	instrucciones, err := os.ReadFile(path)
	if err != nil {
		log.Println("Error leyendo archivo:", err)
		return
	}

	nuevoPID := GenerarNuevoPID()
	pcb := CrearPCB(nuevoPID, "NEW")
	pcb.Instrucciones = strings.Split(string(instrucciones), "\n")

	ColaNew = append(ColaNew, pcb)

	EnviarProcesoAMemoria(pcb.PID, 64) // fijate si querés leer tamaño también
	CanalReady <- struct{}{}           // avisar al planificador largo
}

func FinalizarProceso(pid int) {
	url := fmt.Sprintf("http://%s:%d/finalizar", globals.ConfigGlobal.IPMemoria, globals.ConfigGlobal.PuertoMemoria)

	data := map[string]int{"pid": pid}
	jsonData, _ := json.Marshal(data)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {

		return
	}
	defer resp.Body.Close()

	// Eliminar de todas las colas
	eliminarDeColas(pid)

}

func EscucharComandosPorConsola() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print(">> ")
		if !scanner.Scan() {
			break
		}

		linea := scanner.Text()
		partes := strings.Fields(linea)
		if len(partes) == 0 {
			continue
		}

		switch partes[0] {
		case "iniciar_proceso":
			if len(partes) != 2 {
				fmt.Println("Uso: iniciar_proceso [archivo_pseudocodigo]")
				continue
			}
			IniciarProcesoDesdeArchivo(partes[1])

		case "finalizar_proceso":
			if len(partes) != 2 {
				fmt.Println("Uso: finalizar_proceso [pid]")
				continue
			}
			pid, err := strconv.Atoi(partes[1])
			if err != nil {
				fmt.Println("PID inválido")
				continue
			}
			FinalizarProceso(pid)

		default:
			fmt.Println("Comando no reconocido:", partes[0])
		}
	}
}
