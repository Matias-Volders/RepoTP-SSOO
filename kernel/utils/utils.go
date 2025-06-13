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

/*
	func CrearProcesoInicial(args []string) {
		if len(args) < 3 {
			log.Fatal("Se requieren al menos 2 argumentos: [archivo_pseudocodigo] [tamanio_proceso]")
		}

		archivo := args[1]
		tamanio, err := strconv.Atoi(args[2])
		if err != nil {
			log.Fatalf("El tamaño del proceso debe ser un número entero. Recibido: %s", args[2])
		}

		proceso := CrearPCB(1, "NEW")
		ColaNew = append(ColaNew, proceso)
		CanalNew <- struct{}{}
		log.Printf("🆕 Proceso inicial agregado a Cola NEW: %+v (Archivo: %s, Tamaño: %d)\n", proceso, archivo, tamanio)

		archivoAbs, err := filepath.Abs(args[1])
		if err != nil {
			log.Fatalf("No se pudo obtener la ruta absoluta del archivo: %v", err)
		}
		// ⬇️ Enviarlo a Memoria con archivo
		EnviarProcesoAMemoria(proceso.PID, tamanio, archivo)
	}
*/
func CrearProcesoInicial(args []string) {
	if len(args) < 3 {
		log.Fatal("⚠️ Se requieren 2 argumentos: [archivo_pseudocodigo] [tamanio_proceso]")
	}

	archivoRelativo := args[1]
	tamanio, err := strconv.Atoi(args[2])
	if err != nil {
		log.Fatalf("❌ El tamaño del proceso debe ser un número entero. Recibido: %s", args[2])
	}

	// Obtener la ruta absoluta del archivo
	archivoAbs, err := filepath.Abs(archivoRelativo)
	if err != nil {
		log.Fatalf("❌ No se pudo obtener la ruta absoluta del archivo: %v", err)
	}

	// Crear PCB y agregarlo a la cola NEW
	proceso := CrearPCB(1, "NEW")
	ColaNew = append(ColaNew, proceso)
	CanalNew <- struct{}{}

	log.Printf("🆕 Proceso inicial agregado a NEW: %+v (Archivo: %s, Tamaño: %d)", proceso, archivoAbs, tamanio)

	// Enviarlo a Memoria
	EnviarProcesoAMemoria(proceso.PID, tamanio, archivoAbs)
}

/*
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
	CanalNew <- struct{}{}
	log.Printf("Proceso inicial agregado a Cola NEW: %+v (Archivo: %s, Tamaño: %d)\n", proceso, archivo, tamanio)

	// Enviarlo a Memoria
	EnviarProcesoAMemoria(proceso.PID, tamanio)
}
*/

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
		//NombreDispositivo string `json:"nombre_dispositivo"` // 👈 este es el nombre correcto
	}

	err := json.NewDecoder(r.Body).Decode(&datos)
	if err != nil {
		http.Error(w, "Error leyendo el handshake", http.StatusBadRequest)
		return
	}

	switch datos.Modulo {
	case "Memoria":
		globals.MemoriaListo <- struct{}{}

	case "CPU":
		globals.IPCPU = datos.IP
		globals.PuertoCPU = datos.Puerto

	case "IO":
		//globals.IPIO = datos.IP
		//globals.PuertoIO = datos.Puerto
		globals.IPIO = datos.IP
		globals.PuertoIO = datos.Puerto
		log.Printf("✅ IO registrado: %s:%d", datos.IP, datos.Puerto)
		EnviarIO(6, 10) ///// PRUEBA
		EnviarIO(8, 4)  ///// PRUEBA (para prueba de si puede dos seguidos)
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
	log.Printf("✅ Proceso PID %d enviado a Memoria. Respuesta: %s", pid, string(body))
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

var ColaNew []PCB
var ColaReady []PCB
var ColaBlocked []PCB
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

func DespacharProcesoACPU(pcb PCB) bool {
	jsonData, err := json.Marshal(pcb)
	if err != nil {
		log.Println("Error serializando PCB:", err)
		return false
	}

	//url := "http://localhost:8004/exec"   (a borrar)
	// Puerto de la CPU
	url := fmt.Sprintf("http://127.0.0.1:%d/exec", 8004)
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
		fmt.Printf("espero un proceso")
		//gay un proceso en cola ready
		<-CanalReady
		fmt.Printf("espero cpu libre")
		// Hay CPU disponible
		<-CPUsDisponibles
		fmt.Printf("tengo cpu libre")

		// Tomamos el primer proceso READY
		proceso := ColaReady[0]
		ColaReady = ColaReady[1:]

		// Intentamos despacharlo a la CPU
		if DespacharProcesoACPU(proceso) {
			proceso.EstadoActual = "RUNNING"
			fmt.Printf("Planificador: Proceso PID %d está ahora en RUNNING\n", proceso.PID)
		} else {
			// Falló el despacho, volvemos a ponerlo en READY
			ColaReady = append([]PCB{proceso}, ColaReady...)
			CanalReady <- struct{}{}      // Volvemos a señalar que hay uno en READY
			CPUsDisponibles <- struct{}{} // Devolvemos la CPU
			fmt.Printf("No se pudo despachar el proceso PID %d, vuelve a READY\n", proceso.PID)
		}
	}
}

// -----------------------------------------------------------------------------
// running-->blocked
// -----------------------------------------------------------------------------

func EnviarIO(pid int, tiempo int) {
	fmt.Println("Entro a enviar io") // Prueba
	pedido := struct {
		PID    int `json:"pid"`
		Tiempo int `json:"tiempo"`
	}{
		PID:    pid,
		Tiempo: tiempo,
	}

	jsonData, _ := json.Marshal(pedido)
	fmt.Println("El jsonData es:", jsonData)                                // Prueba
	url := fmt.Sprintf("http://127.0.0.1:%d/io", 8003)                      // La corro solo para prueba // url := fmt.Sprintf("http://%s:%d/io", globals.IPIO, globals.PuertoIO)
	fmt.Println("Antes del Post el tiempo es:", tiempo)                     // Prueba
	fmt.Println("Antes del Post el tiempo segun pedido es:", pedido.Tiempo) // Prueba
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	fmt.Println("El resp es:", resp)                                       // Prueba
	fmt.Println("Antes del enviar error io")                               // Prueba
	fmt.Println("Antes del enviar error io, el tiempo es:", pedido.Tiempo) // Prueba
	if err != nil {
		log.Println("Error al enviar IO:", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("Despues del defer")                    // Prueba
	fmt.Println("Despues del defer tiempo es:", tiempo) // Prueba
	body, _ := io.ReadAll(resp.Body)
	log.Printf("Respuesta de IO: %s", string(body))
}

/*
func EnviarIO(pcb PCB, nombreIO string, tiempo int) {
	ioDestino := globals.IOSRegistrados[nombreIO]
	url := fmt.Sprintf("http://%s:%d/io", ioDestino.IP, ioDestino.Puerto)

	body := map[string]interface{}{
		"pid":    pcb.PID,
		"tiempo": tiempo,
	}
	jsonData, _ := json.Marshal(body)

	http.Post(url, "application/json", bytes.NewBuffer(jsonData))
}

func BloquearProceso(pcb PCB) {
	pcb.EstadoActual = "BLOCKED"
	ColaBlocked = append(ColaBlocked, pcb)
	log.Printf("Proceso PID %d bloqueado por IO", pcb.PID)
}
*/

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
	for i, pcb := range ColaBlocked {
		if pcb.PID == data.PID {
			ColaBlocked = append(ColaBlocked[:i], ColaBlocked[i+1:]...)
			pcb.EstadoActual = "READY"
			ColaReady = append(ColaReady, pcb)
			CPUsDisponibles <- struct{}{} // liberar la CPU
			CanalReady <- struct{}{}
			log.Printf("Proceso PID %d desbloqueado y movido a READY", data.PID)
			fmt.Printf("ENTRE AL IoFinalizadoHandler")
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
		Motivo string `json:"motivo"` // "EXIT", "IO", "YIELD", etc.

	}
	_ = json.NewDecoder(r.Body).Decode(&datos)

	pid := datos.PID
	motivo := datos.Motivo

	// Buscar el proceso por PID en alguna de las colas (READY, RUNNING, etc.)
	// Idealmente, deberías tener una lista de RUNNING para más precisión.

	var proceso *PCB
	for i := range ColaReady {
		if ColaReady[i].PID == pid {
			proceso = &ColaReady[i]
			break
		}
	}

	if proceso == nil {
		//Logger.Error("No se encontró el proceso que devolvió la CPU", "pid", pid)
		fmt.Printf("No se encontró el proceso que devolvió la CPU (%d)", pid)
		return
	}
	fmt.Printf("[KERNEL] Recibido de CPU: PID=%d motivo=%s\n", pid, motivo)
	fmt.Printf("----------------------------------------------------------")
	switch motivo {
	case "EXIT":
		proceso.EstadoActual = "EXIT"
		//Logger.Info(fmt.Sprintf("## (%d) - Finaliza el proceso", pid))
		fmt.Printf("## (%d) - Finaliza el proceso", pid)
		CPUsDisponibles <- struct{}{} // liberar CPU

	case "IO":
		fmt.Printf("ENTRE AL IO PERRITOOO, POR FIN")
		proceso.EstadoActual = "BLOCKED"
		ColaBlocked = append(ColaBlocked, *proceso)
		go EnviarIO(pid, 2) // simulás 2 segundos
		log.Printf("🛑 Proceso PID %d bloqueado por IO", pid)
		//log.Printf("Proceso PID %d bloqueado por IO (%s)", datos.PID, datos.Dispositivo)
		//EnviarIO(pid, 2500) // Ejemplo: 2500 ms fijo
		//Logger.Info(fmt.Sprintf("## (%d) - Bloqueado por IO: DISCO", pid))
		fmt.Printf("## (%d) - Bloqueado por IO: DISCO", pid)
	case "YIELD", "NOOP":
		proceso.EstadoActual = "READY"
		ColaReady = append(ColaReady, *proceso)
		CanalReady <- struct{}{}
		//Logger.Info(fmt.Sprintf("## (%d) - Devuelto a READY tras ejecución", pid))
		fmt.Printf("## (%d) - Devuelto a READY tras ejecución", pid)
		CPUsDisponibles <- struct{}{}

	default:
		//Logger.Warn("Motivo desconocido recibido desde CPU", "motivo", motivo)
		fmt.Printf("Motivo desconocido recibido desde CPU: %s\n", motivo)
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
