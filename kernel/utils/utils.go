package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/kernel/globals"
)

// -----------------------------------------------------------------------------
// Crear proceso inicial cuando arranca el Kernel
// -----------------------------------------------------------------------------

func CrearProcesoInicial(args []string) {
	if len(args) < 3 {
		log.Fatal("Se requieren 2 argumentos: [archivo_pseudocodigo] [tamanio_proceso]")
	}

	archivoRelativo := args[1]
	tamanio, err := strconv.Atoi(args[2])
	if err != nil {
		log.Fatalf("El tamaño del proceso debe ser un número entero. Recibido: %s", args[2])
	}

	// Obtener la ruta absoluta del archivo
	archivoAbs, err := filepath.Abs(archivoRelativo)
	if err != nil {
		log.Fatalf("No se pudo obtener la ruta absoluta del archivo: %v", err)
	}

	// Crear PCB y agregarlo a la cola NEW
	proceso := CrearPCB(1, "NEW")
	ColaNew = append(ColaNew, proceso)
	CanalNew <- struct{}{}

	log.Printf("Proceso inicial agregado a NEW: %+v (Archivo: %s, Tamaño: %d)", proceso, archivoAbs, tamanio)

	// Enviarlo a Memoria
	EnviarProcesoAMemoria(proceso.PID, tamanio, archivoAbs)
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

func ManejarHandshake(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		Modulo string `json:"modulo"`
		IP     string `json:"ip"`
		Puerto int    `json:"puerto"`
		//NombreDispositivo string `json:"nombre_dispositivo"` // este es el nombre correcto
	}

	err := json.NewDecoder(r.Body).Decode(&datos)
	if err != nil {
		http.Error(w, "Error leyendo el handshake", http.StatusBadRequest)
		return
	}

	switch datos.Modulo {
	case "Memoria":
		globals.MemoriaListo <- struct{}{}
		/*
			case "CPU":
				globals.IPCPU = datos.IP
				globals.PuertoCPU = datos.Puerto
		*/
	case "CPU":
		idCPU := fmt.Sprintf("CPU%d", datos.Puerto)
		log.Printf("Guardando proceso en ProcesosEnEjecucion con clave '%s'", idCPU)
		globals.CPUsConectadas[idCPU] = globals.CPURegistrada{
			IP:     datos.IP,
			Puerto: datos.Puerto,
		}
		log.Printf("CPU registrada: %s (%s:%d)", idCPU, datos.IP, datos.Puerto)

	case "IO":
		//globals.IPIO = datos.IP
		//globals.PuertoIO = datos.Puerto
		globals.IPIO = datos.IP
		globals.PuertoIO = datos.Puerto
		log.Printf("IO registrado: %s:%d", datos.IP, datos.Puerto)
	}

	fmt.Fprintln(w, "Hola, soy el Kernel")
}

// -----------------------------------------------------------------------------
// Función que manda un proceso a Memoria para que lo cree si se puede
// -----------------------------------------------------------------------------
func IniciarProcesoHandler(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		Archivo string `json:"archivo"`
		Tamanio int    `json:"tamanio"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	nuevoProceso := CrearPCB(len(ColaNew)+1, "NEW")
	ColaNew = append(ColaNew, nuevoProceso)
	CanalNew <- struct{}{}

	log.Printf("Proceso agregado a Cola NEW: %+v\n", nuevoProceso)

	EnviarProcesoAMemoria(nuevoProceso.PID, datos.Tamanio, datos.Archivo)

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "Proceso creado y listo en READY")
}

func EnviarProcesoAMemoria(pid int, tamanio int, archivo string) {
	// Crear la estructura esperada por Memoria
	proceso := struct {
		PID     int    `json:"pid"`
		Tamano  int    `json:"tamanio"` // clave que Memoria espera
		Archivo string `json:"archivo"` // ruta al archivo .txt
	}{
		PID:     pid,
		Tamano:  tamanio,
		Archivo: archivo,
	}

	// Serializar a JSON
	jsonData, err := json.Marshal(proceso)
	if err != nil {
		log.Println(" Error al convertir el proceso a JSON:", err)
		return
	}

	// Construir URL a Memoria
	url := "http://localhost:8002/init" // a borrar. queremos que no esten hardcodeadas
	//url := fmt.Sprintf("http://%s:%d/init", globals.ConfigGlobal.IPMemoria, globals.ConfigGlobal.PuertoMemoria)

	// Hacer POST
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println(" Error al enviar el proceso a Memoria:", err)
		return
	}
	defer resp.Body.Close()

	// Mostrar respuesta
	body, _ := io.ReadAll(resp.Body)
	log.Printf("Proceso PID %d enviado a Memoria. Respuesta: %s", pid, string(body))
}

/*
func EnviarProcesoAMemoria(pid int, tamanio int) {
	// Creamos una estructura con los datos que espera Memoria (pid y tamaño)
	proceso := ProcesoParaMemoria{
		PID:     pid,
		Tamanio: tamanio
	}

	// Convertimos esa estructura a JSON para poder enviarla por HTTP
	jsonData, err := json.Marshal(proceso)
	if err != nil {
		log.Println("Error al convertir el proceso a JSON:", err)
		return
	}

	// URL del endpoint /init de Memoria

	url := "http://localhost:8002/init" // a borrar. queremos que no esten hardcodeadas
	//url := fmt.Sprintf("http://%s:%d/init", globals.ConfigGlobal.IPMemoria, globals.ConfigGlobal.PuertoMemoria)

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
*/
// -----------------------------------------------------------------------------
// Funciones de la cola de procesos
// -----------------------------------------------------------------------------

var ColaNew []*PCB
var ColaReady []*PCB
var ColaBlocked []*PCB
var CanalReady = make(chan struct{}, 100) // buffer con capacidad 100
var CanalNew = make(chan struct{}, 100)   // buffer con capacidad 100
var CPUsDisponibles = make(chan struct{}, 100)

// -----------------------------------------------------------------------------
// Planificador de Largo Plazo: mueve procesos de NEW a READY automáticamente
// -----------------------------------------------------------------------------

func PlanificadorLargoPlazo() {
	for {
		fmt.Printf(" Señal recibida en CanalNew1")
		<-CanalNew
		fmt.Printf(" Señal recibida en CanalNew2")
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
}

// -----------------------------------------------------------------------------
// Planificador de corto  Plazo: kernel le pasa un proceso a CPU para que empiece a ejecutarlo.
// -----------------------------------------------------------------------------

// var ProcesoEnCPU *PCB
var ProcesosEnEjecucion = make(map[string]*PCB)

func DespacharProcesoACPU(pcb *PCB, ip string, puerto int) bool {
	// Serializar el PCB
	jsonData, err := json.Marshal(pcb)
	if err != nil {
		log.Println("Error serializando PCB:", err)
		return false
	}

	// Construir la URL de la CPU
	url := fmt.Sprintf("http://%s:%d/exec", ip, puerto)

	// Guardar el proceso en el mapa global como en ejecución
	// usamos el puerto como string, porque así lo manda la CPU luego en el POST
	//ProcesosEnEjecucion[strconv.Itoa(puerto)] = pcb
	clave := fmt.Sprintf("%s:%d", ip, puerto)
	ProcesosEnEjecucion[clave] = pcb
	// Enviar el POST a la CPU
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Error enviando proceso a CPU %s:%d: %v", ip, puerto, err)
		// Limpieza en caso de error
		delete(ProcesosEnEjecucion, strconv.Itoa(puerto))
		return false
	}
	defer resp.Body.Close()

	log.Printf("Proceso PID %d despachado a CPU %s:%d", pcb.PID, ip, puerto)
	return true
}

func PlanificadorCortoPlazo() {
	for {
		fmt.Printf("espero un proceso")
		<-CanalReady
		fmt.Printf("espero cpu libre")
		<-CPUsDisponibles
		fmt.Printf("tengo cpu libre")

		// Tomamos el primer proceso READY (ahora es puntero)
		proceso := ColaReady[0]
		ColaReady = ColaReady[1:]

		fmt.Printf("DESPACHANDO PID %d (PC: %d) A CPU\n", proceso.PID, proceso.PC)

		if proceso.EstadoActual != "READY" {
			fmt.Printf("Proceso PID %d no está en estado READY, está en %s. Se descarta de este ciclo.\n", proceso.PID, proceso.EstadoActual)
			continue
		}

		for id, cpu := range globals.CPUsConectadas {
			if _, enUso := ProcesosEnEjecucion[strconv.Itoa(cpu.Puerto)]; !enUso {
				if DespacharProcesoACPU(proceso, cpu.IP, cpu.Puerto) {
					proceso.EstadoActual = "RUNNING"
					log.Printf("Proceso PID %d despachado a %s (%s:%d)", proceso.PID, id, cpu.IP, cpu.Puerto)
				} else {
					// Si falla el envío, volver a READY
					ColaReady = append([]*PCB{proceso}, ColaReady...)
					CanalReady <- struct{}{}
					CPUsDisponibles <- struct{}{}
				}
				break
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
	url := fmt.Sprintf("http://%s:%d/io", globals.IPIO, globals.PuertoIO)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println("Error al enviar IO:", err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	log.Printf("Respuesta de IO: %s", string(body))
}

// Handler para recibir la respuesta de IO cuando termina un proceso bloqueado

func IoFinalizadoHandler(w http.ResponseWriter, r *http.Request) {

	var data struct {
		PID int `json:"pid"`
	}

	///// _ = json.NewDecoder(r.Body).Decode(&data)
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "Solicitud inválida", http.StatusBadRequest)
		return
	}

	log.Printf("Recibido FIN de IO para PID %d", data.PID)

	w.WriteHeader(http.StatusOK)
	// Buscar proceso en BLOCKED y pasarlo a READY

	for i := range ColaBlocked {
		if ColaBlocked[i].PID == data.PID {
			pcb := ColaBlocked[i]
			ColaBlocked = append(ColaBlocked[:i], ColaBlocked[i+1:]...)
			pcb.EstadoActual = "READY"
			ColaReady = append(ColaReady, pcb)
			CPUsDisponibles <- struct{}{}
			CanalReady <- struct{}{}
			log.Printf("Proceso PID %d desbloqueado y movido a READY", data.PID)
			break
		}
	}

	/*
			for i := range ColaBlocked {
			if ColaBlocked[i].PID == data.PID {
				// Copiar antes de borrar
				proceso := ColaBlocked[i]

				// Ahora sí lo podés eliminar
				ColaBlocked = append(ColaBlocked[:i], ColaBlocked[i+1:]...)

				// Actualizás el estado
				proceso.EstadoActual = "READY"

				// Lo mandás a ColaReady
				ColaReady = append(ColaReady, proceso)

				// Avisás que hay un proceso listo
				CPUsDisponibles <- struct{}{}
				CanalReady <- struct{}{}

				log.Printf("Proceso PID %d desbloqueado y movido a READY", data.PID)
				break
			}
		}
	*/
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

// -----------------------------------------------------------------------------
// Recibir lo que la CPU le dice cuando termina de ejecutar un proceso.
// -----------------------------------------------------------------------------

/*
Esta función va a:

Leer el PID y el motivo.

Buscar el PCB correspondiente.

Decidir la acción (EXIT, IO, etc.).

Actualizar colas/estados/logs.
*/
func ProcesoDesdeCPUHandler(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		PID    int    `json:"pid"`
		Motivo string `json:"motivo"`
		PC     int    `json:"pc"`
		CPU    string `json:"cpu"`    // nombre lógico o ID
		Puerto string `json:"puerto"` // nuevo campo
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	fmt.Printf(" Recibido de CPU %s (puerto %s): PID=%d motivo=%s PC=%d\n", datos.CPU, datos.Puerto, datos.PID, datos.Motivo, datos.PC)

	//claveCPU := r.RemoteAddr

	// al proceso le damos el id y el puerto

	clave := fmt.Sprintf("%s:%s", datos.CPU, datos.Puerto)
	proceso := ProcesosEnEjecucion[clave]
	log.Printf("Valor actual en mapa para clave '%s': %+v", datos.CPU, proceso)

	if proceso == nil {
		log.Printf("No se encontró el proceso en ejecución en CPU %s con PID %d", datos.CPU, datos.PID)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	switch datos.Motivo {
	case "EXIT":
		proceso.EstadoActual = "EXIT"
		delete(ProcesosEnEjecucion, datos.CPU)
		log.Printf("Proceso PID %d finalizó", datos.PID)
		CPUsDisponibles <- struct{}{}

	case "IO", "I/O":
		fmt.Printf("Entrando al Ioooooo")
		proceso.EstadoActual = "BLOCKED"
		ColaBlocked = append(ColaBlocked, proceso)
		go EnviarIO(datos.PID, 2)
		delete(ProcesosEnEjecucion, datos.CPU)
		log.Printf("Proceso PID %d bloqueado por IO", datos.PID)
		CPUsDisponibles <- struct{}{}

	case "YIELD", "NOOP":
		// Acá actualizamos el PC recibido
		proceso.PC = datos.PC
		proceso.EstadoActual = "READY"
		ColaReady = append(ColaReady, proceso)
		CanalReady <- struct{}{}
		log.Printf("↩️ Proceso PID %d devuelto a READY con nuevo PC = %d", datos.PID, datos.PC)
		CPUsDisponibles <- struct{}{}

	default:
		log.Printf("Motivo desconocido recibido desde CPU: %s", datos.Motivo)
	}

	w.WriteHeader(http.StatusOK)
}

// MANEJO DE INTERRUPCIONES
func ManejarInterrupcion(w http.ResponseWriter, r *http.Request) {
	pidStr := r.URL.Query().Get("pid")
	if pidStr == "" {
		http.Error(w, "Falta el parámetro 'pid'", http.StatusBadRequest)
		return
	}

	// Por ahora, nunca interrumpimos nada. Siempre devolvemos false.
	respuesta := map[string]bool{
		"interrumpir": false,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(respuesta)
}
