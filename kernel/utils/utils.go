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
	"sync"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/globals"
)

// -----------------------------------------------------------------------------
// Crear proceso inicial cuando arranca el Kernel
// -----------------------------------------------------------------------------

func CrearProcesoInicial(args []string) {
	if len(args) < 3 {
		log.Fatal(" Se requieren 2 argumentos: [archivo_pseudocodigo] [tamanio_proceso]")
	}

	// 📌 Parsear argumentos
	archivoRelativo := args[1]
	tamanio, err := strconv.Atoi(args[2])
	if err != nil {
		log.Fatalf("error creando proceso")
	}

	// 📌 Obtener ruta absoluta del archivo
	archivoAbs, err := filepath.Abs(archivoRelativo)
	if err != nil {
		log.Fatalf(" No se pudo obtener la ruta absoluta del archivo: %v", err)
	}

	// 📌 Crear PCB con estado NEW
	pid := ObtenerSiguientePID() // Según consigna: PID inicial 10 (o el que uses como base)
	proceso := CrearPCB(pid, "NEW")
	proceso.Tamanio = tamanio
	proceso.Archivo = archivoAbs

	// 📌 Agregar a la Cola NEW
	muColaNew.Lock()
	estabaVacia := len(ColaNew) == 0
	ColaNew = append(ColaNew, proceso)
	muColaNew.Unlock()

	if estabaVacia {
		CanalNew <- struct{}{}
	}

	// 📌 Loguear creación
	LogCreacionProceso(pid)
	log.Printf(" Proceso inicial agregado a NEW: %+v", proceso)
}

// -----------------------------------------------------------------------------
// Crear proceso inicial cuando arranca el Kernel
// -----------------------------------------------------------------------------

var contadorPID int
var muPID sync.Mutex

func ObtenerSiguientePID() int {
	muPID.Lock()
	defer muPID.Unlock()
	pid := contadorPID
	contadorPID++
	return pid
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
		Modulo            string `json:"modulo"`
		IP                string `json:"ip"`
		Puerto            int    `json:"puerto"`
		NombreDispositivo string `json:"nombre_dispositivo"` // este es el nombre correcto
	}

	err := json.NewDecoder(r.Body).Decode(&datos)
	if err != nil {
		http.Error(w, "Error leyendo el handshake", http.StatusBadRequest)
		return
	}
	//fmt.Println("el nombre del del dispo es ", datos.NombreDispositivo)
	fmt.Println("el IP del del dispo es ", datos.IP)
	fmt.Println("el puerto del del dispo es ", datos.Puerto)
	fmt.Println("El dispo es ", datos.NombreDispositivo)
	switch datos.Modulo {
	case "Memoria":
		globals.MemoriaListo <- struct{}{}

	case "CPU":
		idCPU := fmt.Sprintf("CPU%d", datos.Puerto) //idCPU := datos.NombreDispositivo
		log.Printf("Guardando proceso en ProcesosEnEjecucion con clave '%s'", idCPU)
		globals.CPUsConectadas[idCPU] = globals.CPURegistrada{
			IP:     datos.IP,
			Puerto: datos.Puerto,
		}
		log.Printf("CPU registrada: %s (%s:%d)", idCPU, datos.IP, datos.Puerto)

		CPUsDisponibles <- struct{}{}

		clave := fmt.Sprintf("%s:%d", datos.IP, datos.Puerto)
		globals.EstadoCPUs[clave] = make(chan struct{}, 1)
		globals.EstadoCPUs[clave] <- struct{}{} // la CPU está libre

	case "IO":
		nuevaIO := globals.DispositivoIO{
			IP:       datos.IP,
			Puerto:   datos.Puerto,
			Nombre:   datos.NombreDispositivo,
			Semaforo: make(chan struct{}, 1),
		}
		nuevaIO.Semaforo <- struct{}{}
		globals.IOSRegistrados = append(globals.IOSRegistrados, nuevaIO)
		fmt.Println("Los globals registrados son:", globals.IOSRegistrados)

		log.Printf(" IO registrado: %s (%s:%d)", datos.NombreDispositivo, datos.IP, datos.Puerto)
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
	nuevoProceso.Tamanio = datos.Tamanio
	muColaNew.Lock()
	ColaNew = append(ColaNew, nuevoProceso)
	muColaNew.Unlock()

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
	url := fmt.Sprintf("http://%s:%d/init", globals.ConfigGlobal.IPMemoria, globals.ConfigGlobal.PuertoMemoria)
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

// -----------------------------------------------------------------------------
// Funciones de la cola de procesos
// -----------------------------------------------------------------------------

var ColaNew []*PCB
var ColaReady []*PCB
var ColaBlocked []*PCB
var ColasBlockedPorDispositivo = make(map[string][]*PCB)
var CanalReady = make(chan struct{}, 100)
var CanalNew = make(chan struct{}, 100)
var CanalSuspReady = make(chan struct{}, 100)
var CPUsDisponibles = make(chan struct{}, 100)
var ColaSuspBlocked []*PCB
var ColaSuspReady []*PCB

var muColaReady sync.Mutex

// var muColas sync.Mutex
var muProcesosEnEjecucion sync.Mutex
var muColaNew sync.Mutex
var muColaBlocked sync.Mutex
var muColaSuspBlocked sync.Mutex
var muColaSuspReady sync.Mutex
var muNuevaCola sync.Mutex
var muCambiarEstado sync.Mutex

//var muEstadoCPUs sync.Mutex

// -----------------------------------------------------------------------------
// funcion cambiadora de estados
// -----------------------------------------------------------------------------

func (pcb *PCB) CambiarEstado(nuevoEstado string) {
	if pcb.EstadoActual == "EXIT" {
		fmt.Printf(" CambiarEstado ignorado para PID %d: ya está en EXIT\n", pcb.PID)
		return
	}

	if pcb.EstadoActual == nuevoEstado {
		fmt.Printf(" CambiarEstado ignorado para PID %d: ya está en %s\n", pcb.PID, nuevoEstado)
		return
	}

	ahora := time.Now()

	if pcb.EstadoActual != "" {
		duracion := ahora.Sub(pcb.InicioEstado).Milliseconds()
		pcb.MetricasTiempo[pcb.EstadoActual] += int(duracion)
	}

	pcb.MetricasContador[nuevoEstado] += 1

	LogCambioEstado(pcb.PID, pcb.EstadoActual, nuevoEstado)

	pcb.EstadoActual = nuevoEstado
	pcb.InicioEstado = ahora
}

// -----------------------------------------------------------------------------
// Planificador de Largo Plazo: mueve procesos de NEW a READY automáticamente
// -----------------------------------------------------------------------------
var NotificarPlanificacionLargoPlazo = make(chan struct{}, 1)

//var mutexNew sync.Mutex

func seleccionarPMCP(cola []*PCB) *PCB {
	if len(cola) == 0 {
		return nil
	}
	menor := cola[0]
	for _, p := range cola[1:] {
		if p.Tamanio < menor.Tamanio {
			menor = p
		}
	}
	return menor
}

func PlanificadorLargoPlazo() {
	for {
		fmt.Printf("\n [LARGO PLAZO] Esperando señal en CanalNew\n")
		<-CanalNew

		switch globals.ConfigGlobal.ReadyIngressAlgorithm {
		case "FIFO":
			planificarLargoFIFO()
		case "PMCP":
			planificarLargoPMCP()
		default:
			fmt.Printf(" Algoritmo de largo plazo inválido: %s\n", globals.ConfigGlobal.ReadyIngressAlgorithm)
			continue
		}
		fmt.Printf("Switch ingresó con ReadyIngressAlgorithm='%s'\n", globals.ConfigGlobal.ReadyIngressAlgorithm)
	}
}

/*
func PlanificadorLargoPlazo() {
	for {
		fmt.Printf("\n [LARGO PLAZO] Esperando señal en CanalNew\n")
		<-CanalNew

		switch globals.ConfigGlobal.ReadyIngressAlgorithm {
		case "FIFO":
			planificarLargoFIFO()
		case "PMCP":
			planificarLargoPMCP()
		default:
			fmt.Printf(" Algoritmo de largo plazo inválido: %s\n", globals.ConfigGlobal.ReadyIngressAlgorithm)
			continue
		}
		fmt.Printf("Switch ingresó con ReadyIngressAlgorithm='%s'\n", globals.ConfigGlobal.ReadyIngressAlgorithm)
	}
}*/

func planificarLargoFIFO() {
	if len(ColaSuspReady) > 0 {
		fmt.Println(" No se puede admitir de NEW: hay procesos en SUSP READY")
		return
	}
	if !HayMemoriaDisponible() {
		fmt.Println(" No hay memoria suficiente para admitir NEW")
		return
	}
	muColaNew.Lock()
	if len(ColaNew) == 0 {
		muColaNew.Unlock()
		fmt.Println("No hay procesos en NEW")
		return
	}
	proceso := ColaNew[0]
	ColaNew = ColaNew[1:]
	muColaNew.Unlock()
	if EnviarProcesoAMemoriaYConfirmar(proceso) {
		muCambiarEstado.Lock()
		proceso.CambiarEstado("READY")
		muCambiarEstado.Unlock()
		muColaReady.Lock()
		ColaReady = append(ColaReady, proceso)
		muColaReady.Unlock()
		CanalReady <- struct{}{}
		fmt.Printf("Proceso PID %d admitido a READY con tamaño %d\n", proceso.PID, proceso.Tamanio)
	} else {
		fmt.Printf(" Memoria rechazó iniciar PID %d → deteniendo ciclo de admisión\n", proceso.PID)
	}
}

func planificarLargoPMCP() {
	if len(ColaSuspReady) > 0 {
		fmt.Println(" No se puede admitir de NEW: hay procesos en SUSP READY")
		return
	}

	if len(ColaNew) == 0 {
		fmt.Println(" Cola NEW vacía, nada que planificar")
		return
	}

	for {
		//  NUEVO: Consultar memoria antes de cada admisión
		if !HayMemoriaDisponible() {
			fmt.Println(" No hay más memoria disponible, deteniendo admisión PMCP")
			break
		}

		menor := seleccionarPMCP(ColaNew)
		if menor == nil {
			fmt.Println(" No hay más procesos seleccionables en NEW")
			break
		}
		muColaNew.Lock()
		ColaNew = removerDeCola(ColaNew, menor)
		muColaNew.Unlock()

		if EnviarProcesoAMemoriaYConfirmar(menor) {
			muCambiarEstado.Lock()
			menor.CambiarEstado("READY")
			muCambiarEstado.Unlock()
			muColaReady.Lock()
			ColaReady = append(ColaReady, menor)
			CanalReady <- struct{}{}
			muColaReady.Unlock()
			fmt.Printf(" Proceso PID %d admitido a READY con tamaño %d\n", menor.PID, menor.Tamanio)
		} else {
			fmt.Printf(" Memoria rechazó iniciar PID %d → deteniendo ciclo de admisión\n", menor.PID)
			break
		}
	}
}

func EnviarProcesoAMemoriaYConfirmar(p *PCB) bool {
	url := fmt.Sprintf("http://%s:%d/init", globals.ConfigGlobal.IPMemoria, globals.ConfigGlobal.PuertoMemoria)

	body, _ := json.Marshal(map[string]interface{}{
		"pid":     p.PID,
		"tamanio": p.Tamanio,
		"archivo": p.Archivo,
	})

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf(" Error al enviar proceso PID %d a /init: %v", p.PID, err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf(" Memoria devolvió error al crear PID %d (status %d)", p.PID, resp.StatusCode)
		return false
	}

	log.Printf(" Proceso PID %d creado exitosamente en Memoria (/init)", p.PID)
	return true
}

// -----------------------------------------------------------------------------
// Planificador de corto  Plazo: kernel le pasa un proceso a CPU para que empiece a ejecutarlo.
// -----------------------------------------------------------------------------

// var ProcesoEnCPU *PCB
var ProcesosEnEjecucion = make(map[string]*PCB)

func DespacharProcesoACPU(pcb *PCB, ip string, puerto int) bool {
	pcb.IP = ip
	pcb.Puerto = puerto
	// Serializar el PCB
	jsonData, err := json.Marshal(pcb)
	if err != nil {
		log.Println("Error serializando PCB:", err)
		return false
	}

	// Construir la URL de la CPU
	url := fmt.Sprintf("http://%s:%d/exec", ip, puerto)

	// Guardar el proceso en el mapa global como en ejecución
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

// -------------------------------------------
// --------------------CORTO PLAZO------------
// -------------------------------------------

func PlanificadorCortoPlazo() {
	fmt.Println("Planificador Corto Plazo INICIADO") // VERIFICACIÓN
	for {
		<-CanalReady
		log.Printf(" Señal recibida en CanalReady (PlanificadorCortoPlazo)")

		switch globals.ConfigGlobal.SchedulerAlgorithm {
		case "FIFO":
			fmt.Println("➡ Entrando a planificarFIFO desde Corto Plazo") // VERIFICACIÓN
			go planificarFIFO()
		case "SJF":
			go planificarSJF()
		case "SRT":
			go planificarSRT()
		default:
			log.Printf("Algoritmo desconocido en config: %s", globals.ConfigGlobal.SchedulerAlgorithm)
		}
	}
}

//var muPlanificador sync.Mutex

func planificarFIFO() {
	fmt.Println("\nIniciando planificarFIFO")

	var proceso *PCB

	// Elegir proceso READY (ya se sabe que hay al menos uno, porque CanalReady despertó)
	fmt.Printf("➡ ColaReady LEN antes de elegir: %d\n", len(ColaReady))

	nuevaCola := []*PCB{}
	for len(ColaReady) > 0 {
		muColaReady.Lock()
		candidato := ColaReady[0]
		ColaReady = ColaReady[1:]
		muColaReady.Unlock()
		fmt.Printf("🔎 Inspeccionando PID=%d Estado=%s\n", candidato.PID, candidato.EstadoActual)

		if candidato.EstadoActual == "READY" {
			proceso = candidato
			fmt.Printf(" Seleccionado PID=%d\n", candidato.PID)
			break
		}
		muNuevaCola.Lock()
		nuevaCola = append(nuevaCola, candidato)
		muNuevaCola.Unlock()

		fmt.Printf("DESCARTADO PID=%d en estado %s\n", candidato.PID, candidato.EstadoActual)
	}
	muColaReady.Lock()
	ColaReady = append(nuevaCola, ColaReady...)
	muColaReady.Unlock()

	if proceso == nil {
		fmt.Println(" ColaReady vacía o sin procesos válidos")
		return
	}

	fmt.Printf(" Esperando CPU disponible para PID=%d\n", proceso.PID)
	<-CPUsDisponibles

	// Intentar encontrar CPU realmente libre
	dispatched := false
	for id, cpu := range globals.CPUsConectadas {
		clave := fmt.Sprintf("%s:%d", cpu.IP, cpu.Puerto)

		muProcesosEnEjecucion.Lock()
		_, enUso := ProcesosEnEjecucion[clave]
		muProcesosEnEjecucion.Unlock()

		if enUso {
			fmt.Printf("CPU OCUPADA, SIGUIENTE\n")
			continue
		}

		fmt.Printf(" CPU LIBRE - Intentando despachar\n")
		if DespacharProcesoACPU(proceso, cpu.IP, cpu.Puerto) {
			muProcesosEnEjecucion.Lock()
			ProcesosEnEjecucion[clave] = proceso
			muProcesosEnEjecucion.Unlock()

			muCambiarEstado.Lock()
			proceso.CambiarEstado("RUNNING")
			muCambiarEstado.Unlock()
			log.Printf(" Proceso PID %d despachado a %s (%s:%d)", proceso.PID, id, cpu.IP, cpu.Puerto)
			dispatched = true
		}
		break
	}

	if !dispatched {
		fmt.Println(" No encontré CPU libre tras obtener token. Reencolando...")
		muColaReady.Lock()
		ColaReady = append([]*PCB{proceso}, ColaReady...)
		muColaReady.Unlock()
		// DEVOLVER EL TOKEN porque no se usó
		CPUsDisponibles <- struct{}{}
		// Y volver a esperar CanalReady en el planificador general
	}
}

/*
func planificarSJF() {
	fmt.Println("\nIniciando planificarSJF")

	var mejor *PCB

	muColaReady.Lock()

	fmt.Printf("➡ ColaReady LEN antes de elegir: %d\n", len(ColaReady))

	nuevaCola := []*PCB{}
	for len(ColaReady) > 0 {
		candidato := ColaReady[0]
		ColaReady = ColaReady[1:]

		fmt.Printf("🔎 Inspeccionando PID=%d Estado=%s Estimación=%.2f\n", candidato.PID, candidato.EstadoActual, candidato.EstimadoRafaga)

		if candidato.EstadoActual != "READY" {
			fmt.Printf(" DESCARTADO PID=%d en estado %s\n", candidato.PID, candidato.EstadoActual)
			continue
		}

		// Primer candidato válido o mejor estimado
		if mejor == nil || candidato.EstimadoRafaga < mejor.EstimadoRafaga {
			if mejor != nil {
				// Guardamos el anterior que era bueno
				nuevaCola = append(nuevaCola, mejor)
			}
			mejor = candidato
		} else {
			nuevaCola = append(nuevaCola, candidato)
		}
	}

	ColaReady = append(nuevaCola, ColaReady...)
	muColaReady.Unlock()

	if mejor == nil {
		fmt.Println(" ColaReady vacía o sin procesos válidos")
		return
	}

	fmt.Printf(" Esperando CPU disponible para PID=%d\n", mejor.PID)
	<-CPUsDisponibles

	// Buscar CPU libre
	dispatched := false
	for _, cpu := range globals.CPUsConectadas {
		clave := fmt.Sprintf("%s:%d", cpu.IP, cpu.Puerto)

		muProcesosEnEjecucion.Lock()
		_, enUso := ProcesosEnEjecucion[clave]
		muProcesosEnEjecucion.Unlock()

		if enUso {
			fmt.Printf(" CPU OCUPADA (%s), saltando\n", clave)
			continue
		}

		fmt.Printf(" CPU LIBRE encontrada: %s\n", clave)
		if DespacharProcesoACPU(mejor, cpu.IP, cpu.Puerto) {
			muProcesosEnEjecucion.Lock()
			ProcesosEnEjecucion[clave] = mejor
			muProcesosEnEjecucion.Unlock()

			mejor.CambiarEstado("RUNNING")

			//  Limpiar ColaReady del proceso despachado
			muColaReady.Lock()
			ColaReady = removerDeColaPorPID(ColaReady, mejor.PID)
			muColaReady.Unlock()

			dispatched = true
			break
		}
	}

	if !dispatched {
		fmt.Println(" No encontré CPU libre tras obtener token. Reencolando...")

		muColaReady.Lock()
		if mejor.EstadoActual == "READY" {
			ColaReady = append([]*PCB{mejor}, ColaReady...)
		} else {
			fmt.Printf(" No se reencola PID=%d porque su estado es %s\n", mejor.PID, mejor.EstadoActual)
		}
		muColaReady.Unlock()

		// Devolver token de CPU porque no se usó
		CPUsDisponibles <- struct{}{}
	}
}
*/

func planificarSJF() {
	fmt.Println("\nIniciando planificarSJF")

	var proceso *PCB

	// Elegir proceso con menor estimación
	fmt.Printf("➡ ColaReady LEN antes de elegir: %d\n", len(ColaReady))

	candidato := seleccionarSJF(ColaReady)
	if candidato != nil {
		muColaReady.Lock()
		ColaReady = removerDeCola(ColaReady, candidato)
		muColaReady.Unlock()
		if candidato.EstadoActual == "READY" {
			proceso = candidato
			fmt.Printf(" Seleccionado PID=%d con estimación %.2f\n", proceso.PID, proceso.EstimadoRafaga)
		}
	}

	if proceso == nil {
		fmt.Println(" No hay proceso READY disponible en ColaReady")
		return
	}

	fmt.Printf(" Esperando token global de CPU disponible para PID=%d\n", proceso.PID)
	<-CPUsDisponibles

	dispatched := false
	for id, cpu := range globals.CPUsConectadas {
		clave := fmt.Sprintf("%s:%d", cpu.IP, cpu.Puerto)

		// 🔁 Intentar usar la CPU mediante semáforo
		select {
		case <-globals.EstadoCPUs[clave]:
			fmt.Printf(" CPU %s libre - Intentando despachar\n", clave)

			if DespacharProcesoACPU(proceso, cpu.IP, cpu.Puerto) {
				ProcesosEnEjecucion[clave] = proceso
				muCambiarEstado.Lock()
				proceso.CambiarEstado("RUNNING")
				muCambiarEstado.Unlock()
				log.Printf(" [SJF] PID %d despachado a %s (%s:%d) con estimación %.2f", proceso.PID, id, cpu.IP, cpu.Puerto, proceso.EstimadoRafaga)
				dispatched = true
			} else {
				// Si falló, devolver token de la CPU
				globals.EstadoCPUs[clave] <- struct{}{}
			}
		default:
			fmt.Printf("⛔ CPU %s ocupada\n", clave)
			continue
		}

		if dispatched {
			break
		}
	}

	if !dispatched {
		fmt.Println(" No encontré CPU libre tras obtener token. Reencolando...")
		muColaReady.Lock()
		ColaReady = append([]*PCB{proceso}, ColaReady...)
		muColaReady.Unlock()
		CPUsDisponibles <- struct{}{} // Devolver token global
	}
}

func planificarSRT() {
	fmt.Println("\nIniciando planificarSRT")

	// Chequear si hay que desalojar algún proceso
	muColaReady.Lock()
	mejorReady := seleccionarSJF(ColaReady)
	muColaReady.Unlock()
	if mejorReady != nil {

		muProcesosEnEjecucion.Lock()
		fmt.Printf("--------------------------------------------------------------")
		fmt.Printf("LEN(ProcesosEnEjecucion): %d\n", len(ProcesosEnEjecucion))
		for k := range ProcesosEnEjecucion {
			fmt.Println("Clave activa en ProcesosEnEjecucion:", k)
		}
		fmt.Printf("--------------------------------------------------------------")
		for idCPU, enCPU := range ProcesosEnEjecucion { // MIRAR ERROR ACA
			fmt.Printf("-------------------------ENTRE AL FOR----------------------------")
			fmt.Printf("Comparando: Ready PID=%d (%.2f) vs CPU PID=%d (%.2f)\n",
				mejorReady.PID, mejorReady.EstimadoRafaga,
				enCPU.PID, enCPU.EstimadoRafaga)

			if mejorReady.EstimadoRafaga < enCPU.EstimadoRafaga {

				fmt.Printf(" Desalojando PID=%d (CPU=%s) por PID=%d con mejor estimación %.2f\n", enCPU.PID, idCPU, mejorReady.PID, mejorReady.EstimadoRafaga)
				LogDesalojoSJF(enCPU.PID)
				EnviarInterrupcionCPU(idCPU)

			}
		}
	}
	// Reutilizamos la lógica de SJF para despachar al mejor proceso
	planificarSJF()
}

/*
func planificarSJF() {
	for {
		<-CPUsDisponibles

		var proceso *PCB

		muColaReady.Lock()
		for len(ColaReady) > 0 {
			candidato := seleccionarSJF(ColaReady)
			ColaReady = removerDeCola(ColaReady, candidato)
			if candidato.EstadoActual == "READY" {
				proceso = candidato
				break
			}
			fmt.Printf(" planificarSJF: removiendo PID %d en estado %s\n", candidato.PID, candidato.EstadoActual)
		}
		muColaReady.Unlock()

		if proceso == nil {
			CPUsDisponibles <- struct{}{}
			continue
		}

		for _, cpu := range globals.CPUsConectadas {
			muProcesosEnEjecucion.Lock()
			_, enUso := ProcesosEnEjecucion[strconv.Itoa(cpu.Puerto)]
			if !enUso {
				ProcesosEnEjecucion[strconv.Itoa(cpu.Puerto)] = proceso
			}
			muProcesosEnEjecucion.Unlock()

			if enUso {
				continue
			}

			if DespacharProcesoACPU(proceso, cpu.IP, cpu.Puerto) {
				proceso.CambiarEstado("RUNNING")
				log.Printf(" [SJF] PID %d despachado a CPU %s:%d con estimación %.2f", proceso.PID, cpu.IP, cpu.Puerto, proceso.EstimadoRafaga)
			} else {
				muColaReady.Lock()
				ColaReady = append([]*PCB{proceso}, ColaReady...)
				muColaReady.Unlock()
				CanalReady <- struct{}{}
				CPUsDisponibles <- struct{}{}
			}
			break
		}
	}
}

func planificarSRT() {
	for {
		<-CanalReady

		muProcesosEnEjecucion.Lock()
		for idCPU, procesoEnCPU := range ProcesosEnEjecucion {
			mejorEnReady := seleccionarSJF(ColaReady)
			if mejorEnReady != nil && mejorEnReady.EstimadoRafaga < procesoEnCPU.EstimadoRafaga {
				log.Printf(" Desalojando CPU %s: PID %d por PID %d", idCPU, procesoEnCPU.PID, mejorEnReady.PID)
				LogDesalojoSJF(procesoEnCPU.PID)
				EnviarInterrupcionCPU(idCPU)
			}
		}
		muProcesosEnEjecucion.Unlock()

		<-CPUsDisponibles

		var proceso *PCB

		muColaReady.Lock()
		for len(ColaReady) > 0 {
			candidato := seleccionarSJF(ColaReady)
			ColaReady = removerDeCola(ColaReady, candidato)
			if candidato.EstadoActual == "READY" {
				proceso = candidato
				break
			}
			fmt.Printf(" planificarSRT: removiendo PID %d en estado %s\n", candidato.PID, candidato.EstadoActual)
		}
		muColaReady.Unlock()

		if proceso == nil {
			CPUsDisponibles <- struct{}{}
			continue
		}

		for _, cpu := range globals.CPUsConectadas {
			muProcesosEnEjecucion.Lock()
			_, enUso := ProcesosEnEjecucion[strconv.Itoa(cpu.Puerto)]
			if !enUso {
				ProcesosEnEjecucion[strconv.Itoa(cpu.Puerto)] = proceso
			}
			muProcesosEnEjecucion.Unlock()

			if enUso {
				continue
			}

			if DespacharProcesoACPU(proceso, cpu.IP, cpu.Puerto) {
				proceso.CambiarEstado("RUNNING")
				log.Printf(" [SRT] PID %d despachado a CPU %s:%d con estimación %.2f", proceso.PID, cpu.IP, cpu.Puerto, proceso.EstimadoRafaga)
			} else {
				muColaReady.Lock()
				ColaReady = append([]*PCB{proceso}, ColaReady...)
				muColaReady.Unlock()
				CanalReady <- struct{}{}
				CPUsDisponibles <- struct{}{}
			}
			break
		}
	}
}
*/

// FUNCIONES QUE USAN LOS PLANIS

func seleccionarSJF(cola []*PCB) *PCB {
	if len(cola) == 0 {
		return nil
	}
	elegido := cola[0]
	for _, p := range cola[1:] {
		if p.EstimadoRafaga < elegido.EstimadoRafaga {
			elegido = p
		}
	}
	return elegido
}
func removerDeCola(cola []*PCB, objetivo *PCB) []*PCB {
	muNuevaCola.Lock()
	nuevaCola := []*PCB{}
	muNuevaCola.Unlock()
	for _, p := range cola {

		if p != objetivo {
			muNuevaCola.Lock()
			nuevaCola = append(nuevaCola, p)
			muNuevaCola.Unlock() //LINEA HASTA LA QUE LLEGUE PONIENDO MUTEX
		}
	}
	return nuevaCola
}

func EnviarInterrupcionCPU(idCPU string) {
	url := fmt.Sprintf("http://%s/interrumpir", idCPU)
	_, err := http.Get(url)
	if err != nil {
		log.Printf(" Error enviando interrupción a CPU %s: %v", idCPU, err)
	} else {
		log.Printf(" Interrupción enviada a CPU %s", idCPU)
	}
}

// -----------------------------------------------------------------------------
// running-->blocked
// -----------------------------------------------------------------------------
func DispositivoConectado(dispositivo string) bool {
	for _, disp := range globals.IOSRegistrados {
		if disp.Nombre == dispositivo {
			return true
		}
	}
	return false
}

func DatosDispositivoLibre(dispositivo string) *globals.DispositivoIO {
	for i := range globals.IOSRegistrados {
		d := &globals.IOSRegistrados[i]
		if d.Nombre != dispositivo {
			continue
		}
		// Intentar reservar el semáforo
		<-d.Semaforo
		return d
	}
	return nil
}

// Para quitar de los dispositivos libres cuando se desconecta el IO
func QuitarDispositivo(s []globals.DispositivoIO, nombre string, ip string, puerto int) []globals.DispositivoIO {
	for i, disp := range s {
		if disp.Nombre == nombre && disp.IP == ip && disp.Puerto == puerto {
			fmt.Println("Dispositivo Quitado")
			s = append(s[:i], s[i+1:]...)
			return s
		}
	}
	return s
}

/*
func OcuparIO(nombre string, ip string, puerto int) {
	for i, disp := range globals.IOSRegistrados {
		if disp.Nombre == nombre && disp.IP == ip && disp.Puerto == puerto {
			globals.IOSRegistrados[i].Ocupado = true
		}
	}
}

func LiberarIO(nombre string, ip string, puerto int) {
	for i, disp := range globals.IOSRegistrados {
		if disp.Nombre == nombre && disp.IP == ip && disp.Puerto == puerto {
			globals.IOSRegistrados[i].Ocupado = false
		}
	}
}
*/
/*
	func CambiarOcupadoIO(nombre string, ip string, puerto int) {
		for i, disp := range globals.IOSRegistrados {
			if disp.Nombre == nombre && disp.IP == ip && disp.Puerto == puerto {
				globals.IOSRegistrados[i].Ocupado = !globals.IOSRegistrados[i].Ocupado
			}
		}
	}
*/
func EnviarIO(dispositivo string, pid int, tiempo int, disp *globals.DispositivoIO) {
	pedido := struct {
		PID         int    `json:"pid"`
		Dispositivo string `json:"dispositivo"`
		Tiempo      int    `json:"tiempo"`
	}{
		PID:         pid,
		Dispositivo: dispositivo,
		Tiempo:      tiempo,
	}
	/*
		ipIOObjetivo, puertoIOObjetivo := DatosDispositivoLibre(dispositivo)
		OcuparIO(dispositivo, ipIOObjetivo, puertoIOObjetivo)
	*/
	//Agregar el err
	jsonData, _ := json.Marshal(pedido)
	//url := fmt.Sprintf("http://%s:%d/io", ip, puerto)
	//dispositivosDisponibles
	url := fmt.Sprintf("http://%s:%d/io", disp.IP, disp.Puerto)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println("Error al enviar IO:", err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	log.Printf("Respuesta de IO: %s", string(body))
}

/*
func IoFinalizadoHandler(w http.ResponseWriter, r *http.Request) {
	muColas.Lock()
	defer muColas.Unlock()

	var data struct {
		PID         int    `json:"pid"`
		Dispositivo string `json:"dispositivo"`
		IP          string `json:"ip"`
		Puerto      int    `json:"puerto"`
	}

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "Solicitud inválida", http.StatusBadRequest)
		return
	}
	CambiarOcupadoIO(data.Dispositivo, data.IP, data.Puerto)
	log.Printf(" Recibido FIN de IO para PID %d", data.PID)

	// 1. SUSP_BLOCKED → SUSP_READY
	for i, p := range ColaSuspBlocked {
		if p.PID == data.PID {
			muColaSuspBlocked.Lock()
			ColaSuspBlocked = append(ColaSuspBlocked[:i], ColaSuspBlocked[i+1:]...)
			muColaSuspBlocked.Unlock()
			p.CambiarEstado("SUSP_READY")
			muColaSuspReady.Lock()
			ColaSuspReady = append(ColaSuspReady, p)
			muColaSuspReady.Unlock()
			log.Printf(" PID %d pasó de SUSP.BLOCKED a SUSP.READY", p.PID)

			// Intentar traerlo a memoria
			go VerificarAdmisiones()
			w.WriteHeader(http.StatusOK)
			return
		}
	}

	// 2. BLOCKED → READY
	for i, p := range ColaBlocked {
		if p.PID == data.PID {
			muColaBlocked.Lock()
			ColaBlocked = append(ColaBlocked[:i], ColaBlocked[i+1:]...)
			muColaBlocked.Unlock()

			if p.EstadoActual == "EXIT" {
				log.Printf(" Handler IO: PID %d ya está en EXIT, no se encola a READY.", p.PID)
				w.WriteHeader(http.StatusOK)
				return
			}

			p.CambiarEstado("READY")
			LogFinIO(p.PID)

			if p.CancelarSuspension != nil {
				close(p.CancelarSuspension)
				p.CancelarSuspension = nil
			}

			//  Encolado y señal al planificador en un solo lugar
			reencolarSiCorresponde(p)

			w.WriteHeader(http.StatusOK)
			return
		}
	}

	log.Printf("PID %d no encontrado ni en BLOCKED ni en SUSP_BLOCKED", data.PID)
	w.WriteHeader(http.StatusNotFound)
}*/

func IoFinalizadoHandler(w http.ResponseWriter, r *http.Request) {

	//muColas.Lock()
	//defer muColas.Unlock()

	var data struct {
		PID         int    `json:"pid"`
		Dispositivo string `json:"io"`
		IP          string `json:"ip"`
		Puerto      int    `json:"puerto"`
	}

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "Solicitud inválida", http.StatusBadRequest)
		return
	}

	for i := range globals.IOSRegistrados {
		d := &globals.IOSRegistrados[i]
		fmt.Printf("Previo a liberar, nombre: %s, de IP: %s y de puerto %d.", data.Dispositivo, data.IP, data.Puerto)
		fmt.Printf("Previo a liberar, nombre: %s, de IP: %s y de puerto %d.", d.Nombre, d.IP, d.Puerto)
		if d.Nombre == data.Dispositivo && d.IP == data.IP && d.Puerto == data.Puerto {
			fmt.Printf("Se liberó la IO de nombre: %s, de IP: %s y de puerto %d.", data.Dispositivo, d.IP, d.Puerto)
			d.Semaforo <- struct{}{}
			break
		}
	}
	log.Printf(" Recibido FIN de IO para PID %d", data.PID)

	// 1 Si el proceso estaba en SUSP_BLOCKED → pasa a SUSP_READY
	for i, p := range ColaSuspBlocked {
		if p.PID == data.PID {
			muColaSuspBlocked.Lock()
			ColaSuspBlocked = append(ColaSuspBlocked[:i], ColaSuspBlocked[i+1:]...)
			muColaSuspBlocked.Unlock()

			muCambiarEstado.Lock()
			p.CambiarEstado("SUSP_READY")
			muCambiarEstado.Unlock()

			muColaSuspReady.Lock()
			ColaSuspReady = append(ColaSuspReady, p)
			muColaSuspReady.Unlock()

			log.Printf(" PID %d pasó de SUSP.BLOCKED a SUSP.READY", p.PID)

			//  Intentar traerlo a memoria
			go VerificarAdmisiones()
			w.WriteHeader(http.StatusOK)
			return
		}
	}

	// 2 Si estaba en BLOCKED → pasa a READY y se cancela su suspensión
	for i, p := range ColaBlocked {
		if p.PID == data.PID {
			muColaBlocked.Lock()
			ColaBlocked = append(ColaBlocked[:i], ColaBlocked[i+1:]...)
			muColaBlocked.Unlock()
			//  Check importante
			if p.EstadoActual == "EXIT" {
				fmt.Printf(" Handler IO: PID %d ya está en EXIT, no se encola a READY.\n", p.PID)
				w.WriteHeader(http.StatusOK)
				return
			}

			muCambiarEstado.Lock()
			p.CambiarEstado("READY")
			muCambiarEstado.Unlock()
			muColaReady.Lock()
			ColaReady = append(ColaReady, p)
			muColaReady.Unlock()
			LogFinIO(p.PID)

			// Cancelar timer de suspensión si estaba corriendo
			if p.CancelarSuspension != nil {
				close(p.CancelarSuspension)
				p.CancelarSuspension = nil
			}

			select {
			case CanalReady <- struct{}{}:
				// Aviso si estaba vacío
			default:
				// No hago nada si ya estaba con señal pendiente
			}

			w.WriteHeader(http.StatusOK)
			return
		}
	}

	log.Printf("PID %d no encontrado ni en BLOCKED ni en SUSP_BLOCKED", data.PID)
	w.WriteHeader(http.StatusNotFound)
}

func MuerteIO(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Dispositivo string `json:"io"`
		IP          string `json:"ip"`
		Puerto      int    `json:"puerto"`
	}

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "Solicitud inválida", http.StatusBadRequest)
		return
	}
	//Prueba:
	fmt.Printf("El nombre es %s, el ip es %s y el puerto es %d", data.Dispositivo, data.IP, data.Puerto)
	for i := range globals.IOSRegistrados {
		d := &globals.IOSRegistrados[i]
		if d.Nombre == data.Dispositivo && d.IP == data.IP && d.Puerto == data.Puerto {
			d.Semaforo <- struct{}{}
			break
		}
	}
	globals.IOSRegistrados = QuitarDispositivo(globals.IOSRegistrados, data.Dispositivo, data.IP, data.Puerto)
	fmt.Println("Los globals registrados son:", globals.IOSRegistrados)
	log.Printf(" Recibido Muerte de IO para %s, %s, %d.", data.Dispositivo, data.IP, data.Puerto)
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

// -----------------------------------------------------------------------------
// EJECUCION DE INSTRUCCIONES
// -----------------------------------------------------------------------------
func EnviarInterrupcion(ip string, puerto int) {
	url := fmt.Sprintf("http://%s:%d/interrupt", ip, puerto)
	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		log.Printf("Error enviando interrupción a CPU %s:%d → %v", ip, puerto, err)
		return
	}
	defer resp.Body.Close()
	log.Printf("Interrupción enviada a CPU %s:%d", ip, puerto)
}

/*

func ProcesoDesdeCPUHandler(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		PID         int    `json:"pid"`
		Motivo      string `json:"motivo"`
		PC          int    `json:"pc"`
		CPU         string `json:"cpu"` // ID
		Puerto      string `json:"puerto"`
		Dispositivo string `json:"dispositivo"` // para IO
		Tiempo      int    `json:"tiempo"`      // para IO
		Duracion    int    `json:"duracion"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	fmt.Printf(" Recibido de CPU %s (puerto %s): PID=%d motivo=%s PC=%d\n", datos.CPU, datos.Puerto, datos.PID, datos.Motivo, datos.PC)

	puertoInt, _ := strconv.Atoi(datos.Puerto)
	clave := fmt.Sprintf("%s:%d", datos.CPU, puertoInt)
	proceso := ProcesosEnEjecucion[clave]

	if globals.ConfigGlobal.SchedulerAlgorithm == "SJF" || globals.ConfigGlobal.SchedulerAlgorithm == "SRT" {
		if datos.Duracion > 0 {
			if datos.Motivo == "NO_OP" || datos.Motivo == "NOOP" || datos.Motivo == "EXIT" || datos.Motivo == "IO" || datos.Motivo == "INTERRUPCION" {
				manejarDevolucionDeCPU(proceso, datos.Duracion)
			}
		}

		switch datos.Motivo {
		case "INTERRUPCION":
			reencolarSiCorresponde(proceso)
		case "NOOP":

			reencolarSiCorresponde(proceso)
		case "EXIT":
			proceso.CambiarEstado("EXIT")

			// Loguear fin de proceso
			LogFinProceso(proceso.PID)

			// Loguear métricas
			metricas := make(map[string]struct{ Count, Time int })
			for estado, count := range proceso.MetricasContador {
				metricas[estado] = struct{ Count, Time int }{
					Count: count,
					Time:  proceso.MetricasTiempo[estado],
				}
			}
			LogMetricasEstado(proceso.PID, metricas)

			// Notificar a Memoria
			NotificarFinProcesoAMemoria(proceso.PID)
			muColaReady.Lock()
			ColaReady = removerDeColaPorPID(ColaReady, proceso.PID)
			muColaReady.Unlock()
			//  LIBERAR CPU (clave = ip:puerto real)
			muProcesosEnEjecucion.Lock()
			delete(ProcesosEnEjecucion, clave)
			muProcesosEnEjecucion.Unlock()
			log.Printf("Eliminado proceso en ejecución en clave %s", clave)

			//  TOKEN GLOBAL
			select {
			case CPUsDisponibles <- struct{}{}:
				log.Printf(" Token devuelto a CPUsDisponibles (EXIT)")
			default:
				log.Printf(" CPUsDisponibles ya estaba lleno (EXIT)")
			}

			//  TOKEN POR CPU
			if sem, ok := globals.EstadoCPUs[clave]; ok {
				select {
				case sem <- struct{}{}:
					log.Printf(" CPU %s liberada correctamente (EXIT)", clave)
				default:
					log.Printf(" CPU %s ya estaba libre (EXIT)", clave)
				}
			} else {
				log.Printf(" No existe EstadoCPUs para clave '%s', NO se libera nada", clave)
			}

			//  Verificar si hay procesos pendientes en READY
			muColaReady.Lock()
			if len(ColaReady) > 0 {
				log.Printf(" Hay procesos en READY al terminar PID %d. Notificando planificador.", datos.PID)
				CanalReady <- struct{}{}
			}
			muColaReady.Unlock()

			// 🌱 Intentar replanificar (ingresar procesos desde swap o new)
			go VerificarAdmisiones()

		case "IO", "I/O":
			// Validar que exista el dispositivo
			if !DispositivoConectado(datos.Dispositivo) {
				log.Printf("Dispositivo IO inválido solicitado: %s", datos.Dispositivo)
				proceso.CambiarEstado("EXIT")
				LogFinProceso(proceso.PID)
				muProcesosEnEjecucion.Lock()
				delete(ProcesosEnEjecucion, clave)
				muProcesosEnEjecucion.Unlock()
				CPUsDisponibles <- struct{}{}
				return
			}
			// Cambiar a estado BLOQUEADO
			proceso.PC = datos.PC
			proceso.CambiarEstado("BLOCKED")

			// Encolar en la cola específica del dispositivo
			muColaBlocked.Lock()
			ColaBlocked = append(ColaBlocked, proceso)
			muColaBlocked.Unlock()
			ColasBlockedPorDispositivo[datos.Dispositivo] = append(ColasBlockedPorDispositivo[datos.Dispositivo], proceso)
			// Enviar al módulo IO
			go EnviarIO(datos.Dispositivo, datos.PID, datos.Tiempo)
			// Loguear el motivo del bloqueo
			log.Printf("Proceso PID %d bloqueado por IO %s", datos.PID, datos.Dispositivo)
			LogBloqueoIO(proceso.PID, datos.Dispositivo)
			ip := datos.CPU
			puerto, _ := strconv.Atoi(datos.Puerto)
			EnviarInterrupcion(ip, puerto)
			// Iniciar timer de suspensión
			go iniciarTimerSuspension(proceso)
			muProcesosEnEjecucion.Lock()
			delete(ProcesosEnEjecucion, clave)
			muProcesosEnEjecucion.Unlock()
			CPUsDisponibles <- struct{}{}
			select {
			case globals.EstadoCPUs[clave] <- struct{}{}:
				// ok
			default:
				log.Printf(" EstadoCPUs[%s] ya estaba libre, no se reinserta token", clave)
			}

		case "DUMP_MEMORY":
			log.Printf(" Recibida syscall DUMP del PID %d", datos.PID)
			LogSyscall(proceso.PID, "DUMP_MEMORY")
			proceso.PC = datos.PC

			// Ejecutar el "bloqueo" y la solicitud de dump a Memoria
			HandlerSyscallDumpInternal(proceso, datos.CPU, datos.Puerto, datos.PC)

		default: //FALTAN DEMAS INSTRUCCIONES (MAYBE)
			log.Printf("Motivo desconocido recibido desde CPU: %s", datos.Motivo)
		}

		w.WriteHeader(http.StatusOK)
	}
}
*/

func ProcesoDesdeCPUHandler(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		PID         int    `json:"pid"`
		Motivo      string `json:"motivo"`
		PC          int    `json:"pc"`
		CPU         string `json:"cpu"` // ID
		Puerto      string `json:"puerto"`
		Dispositivo string `json:"dispositivo"` // para IO
		Tiempo      int    `json:"tiempo"`      // para IO
		Duracion    int    `json:"duracion"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	fmt.Printf(" Recibido de CPU %s (puerto %s): PID=%d motivo=%s PC=%d\n", datos.CPU, datos.Puerto, datos.PID, datos.Motivo, datos.PC)

	puertoInt, _ := strconv.Atoi(datos.Puerto)
	clave := fmt.Sprintf("%s:%d", datos.CPU, puertoInt)
	proceso := ProcesosEnEjecucion[clave]

	if globals.ConfigGlobal.SchedulerAlgorithm == "SJF" {
		if datos.Duracion > 0 {
			if datos.Motivo == "IO" || datos.Motivo == "DUMP_MEMORY" {
				manejarDevolucionDeCPU(proceso, datos.Duracion)
			}
		}
	}
	if globals.ConfigGlobal.SchedulerAlgorithm == "SRT" {
		if datos.Duracion > 0 {
			if datos.Motivo == "IO" || datos.Motivo == "NOOP" || datos.Motivo == "NO_OP" || datos.Motivo == "DUMP_MEMORY" {
				manejarDevolucionDeCPU(proceso, datos.Duracion)
			}
		}
	}
	/*
		if (globals.ConfigGlobal.SchedulerAlgorithm == "SJF" || globals.ConfigGlobal.SchedulerAlgorithm == "SRT") &&
			(datos.Motivo == "NOOP" || datos.Motivo == "INTERRUPCION") &&
			datos.Duracion > 0 {
			manejarDevolucionDeCPU(proceso, datos.Duracion)
		}

		/*
			if globals.ConfigGlobal.SchedulerAlgorithm == "SJF" || globals.ConfigGlobal.SchedulerAlgorithm == "SRT" {
				if datos.Duracion > 0 {
					manejarDevolucionDeCPU(proceso, datos.Duracion)
				}
			}

			/*if globals.ConfigGlobal.SchedulerAlgorithm == "SJF" || globals.ConfigGlobal.SchedulerAlgorithm == "SRT" {
			if datos.Duracion > 0 {
				if datos.Motivo == "NO_OP" || datos.Motivo == "NOOP" || datos.Motivo == "EXIT" || datos.Motivo == "IO" || datos.Motivo == "INTERRUPCION" {
					manejarDevolucionDeCPU(proceso, datos.Duracion)
				}
			}*/
	switch datos.Motivo {
	case "INTERRUPCION":
		reencolarSiCorresponde(proceso)
	case "NOOP", "NO_OP":
		reencolarSiCorresponde(proceso)
	case "EXIT":
		muCambiarEstado.Lock()
		proceso.CambiarEstado("EXIT")
		muCambiarEstado.Unlock()

		// Loguear fin de proceso
		LogFinProceso(proceso.PID)

		// Loguear métricas
		metricas := make(map[string]struct{ Count, Time int })
		for estado, count := range proceso.MetricasContador {
			metricas[estado] = struct{ Count, Time int }{
				Count: count,
				Time:  proceso.MetricasTiempo[estado],
			}
		}
		LogMetricasEstado(proceso.PID, metricas)

		// Notificar a Memoria
		NotificarFinProcesoAMemoria(proceso.PID)
		muColaReady.Lock()
		ColaReady = removerDeColaPorPID(ColaReady, proceso.PID)
		muColaReady.Unlock()
		//  LIBERAR CPU (clave = ip:puerto real)
		muProcesosEnEjecucion.Lock()
		delete(ProcesosEnEjecucion, clave)
		muProcesosEnEjecucion.Unlock()
		log.Printf("Eliminado proceso en ejecución en clave %s", clave)

		//  TOKEN GLOBAL
		select {
		case CPUsDisponibles <- struct{}{}:
			log.Printf(" Token devuelto a CPUsDisponibles (EXIT)")
		default:
			log.Printf(" CPUsDisponibles ya estaba lleno (EXIT)")
		}

		//  TOKEN POR CPU
		if sem, ok := globals.EstadoCPUs[clave]; ok {
			select {
			case sem <- struct{}{}:
				log.Printf(" CPU %s liberada correctamente (EXIT)", clave)
			default:
				log.Printf(" CPU %s ya estaba libre (EXIT)", clave)
			}
		} else {
			log.Printf(" No existe EstadoCPUs para clave '%s', NO se libera nada", clave)
		}

		//  Verificar si hay procesos pendientes en READY
		muColaReady.Lock()
		if len(ColaReady) > 0 {
			log.Printf(" Hay procesos en READY al terminar PID %d. Notificando planificador.", datos.PID)
			select {
			case CanalReady <- struct{}{}:
				// Aviso si estaba vacío
			default:
				// No hago nada si ya estaba con señal pendiente
			}
		}
		muColaReady.Unlock()

		// 🌱 Intentar replanificar (ingresar procesos desde swap o new)
		go VerificarAdmisiones()

	case "IO", "I/O":
		// Validar que exista el dispositivo
		if !DispositivoConectado(datos.Dispositivo) {
			log.Printf("Dispositivo IO inválido solicitado: %s", datos.Dispositivo)
			muCambiarEstado.Lock()
			proceso.CambiarEstado("EXIT")
			muCambiarEstado.Unlock()
			LogFinProceso(proceso.PID)
			delete(ProcesosEnEjecucion, clave)
			CPUsDisponibles <- struct{}{}
			return
		}
		LogSyscall(proceso.PID, "IO")
		// Cambiar a estado BLOQUEADO
		proceso.PC = datos.PC
		muCambiarEstado.Lock()
		proceso.CambiarEstado("BLOCKED")
		muCambiarEstado.Unlock()
		select {
		case CanalReady <- struct{}{}:
			// Aviso si estaba vacío
		default:
			// No hago nada si ya estaba con señal pendiente
		}

		delete(ProcesosEnEjecucion, clave)
		CPUsDisponibles <- struct{}{}
		select {
		case globals.EstadoCPUs[clave] <- struct{}{}:
			// ok
		default:
			log.Printf(" EstadoCPUs[%s] ya estaba libre, no se reinserta token", clave)
		}

		// Encolar en la cola específica del dispositivo
		muColaBlocked.Lock()
		ColaBlocked = append(ColaBlocked, proceso)
		muColaBlocked.Unlock()
		ColasBlockedPorDispositivo[datos.Dispositivo] = append(ColasBlockedPorDispositivo[datos.Dispositivo], proceso)
		// Enviar al módulo IO

		disp := DatosDispositivoLibre(datos.Dispositivo)
		if disp == nil {
			log.Printf("No hay IO disponible de tipo %s", datos.Dispositivo)
			return
		}
		// Usar disp.IP y disp.Puerto
		// El semáforo ya está tomado
		go EnviarIO(datos.Dispositivo, datos.PID, datos.Tiempo, disp)
		// Loguear el motivo del bloqueo
		log.Printf("Proceso PID %d bloqueado por IO %s", datos.PID, datos.Dispositivo)
		LogBloqueoIO(proceso.PID, datos.Dispositivo)
		ip := datos.CPU
		puerto, _ := strconv.Atoi(datos.Puerto)
		EnviarInterrupcion(ip, puerto)
		// Iniciar timer de suspensión
		go iniciarTimerSuspension(proceso)

		/*
			muProcesosEnEjecucion.Lock()
			delete(ProcesosEnEjecucion, clave)
			muProcesosEnEjecucion.Unlock()
			CPUsDisponibles <- struct{}{}
			select {
			case globals.EstadoCPUs[clave] <- struct{}{}:
				// ok
			default:
				log.Printf(" EstadoCPUs[%s] ya estaba libre, no se reinserta token", clave)
			}

			/*
				case "INTERRUPCION":
					proceso.CambiarEstado("READY")
					CanalReady <- struct{}{}

						case "NOOP", "NO_OP":
							// Acá actualizamos el PC recibido

							if globals.ConfigGlobal.SchedulerAlgorithm == "FIFO" {
								proceso.PC = datos.PC
								log.Printf("FIFO - PID %d avanzó NOOP con PC=%d", datos.PID, datos.PC)
								CanalReady <- struct{}{}
							} else {
								log.Printf(" Ignorado NOOP recibido en modo %s (PID=%d)", globals.ConfigGlobal.SchedulerAlgorithm, datos.PID)
							}
		*/

	case "DUMP_MEMORY":
		log.Printf(" Recibida syscall DUMP del PID %d", datos.PID)
		LogSyscall(proceso.PID, "DUMP_MEMORY")
		proceso.PC = datos.PC

		// Ejecutar el "bloqueo" y la solicitud de dump a Memoria
		HandlerSyscallDumpInternal(proceso, datos.CPU, datos.Puerto, datos.PC)

	default: //FALTAN DEMAS INSTRUCCIONES (MAYBE)
		log.Printf("Motivo desconocido recibido desde CPU: %s", datos.Motivo)
	}

	w.WriteHeader(http.StatusOK)
}

func estaEnEjecucion(pid int) bool {
	muProcesosEnEjecucion.Lock()
	defer muProcesosEnEjecucion.Unlock()
	for _, p := range ProcesosEnEjecucion {
		if p.PID == pid {
			return true
		}
	}
	return false
}

func reencolarSiCorresponde(p *PCB) {

	if p.EstadoActual != "READY" {
		log.Printf(" PID %d no está en READY, no se reencola", p.PID)
		return
	}
	if estaEnEjecucion(p.PID) {
		log.Printf(" PID %d está ejecutando, no se reencola", p.PID)
		return
	}
	// Verificamos si ya está en la ColaReady
	muColaReady.Lock()
	defer muColaReady.Unlock()
	for _, existente := range ColaReady {
		if existente.PID == p.PID {
			log.Printf(" PID %d ya está en ColaReady, no se reencola", p.PID)
			return
		}
	}

	ColaReady = append(ColaReady, p)
	select {
	case CanalReady <- struct{}{}:
		log.Printf(" Señal enviada a CanalReady para PID %d", p.PID)
	default:
		log.Printf(" CanalReady ya tenía señal pendiente al reencolar PID %d", p.PID)
	}

}

func removerDeColaPorPID(cola []*PCB, pid int) []*PCB {
	nuevaCola := []*PCB{}
	for _, p := range cola {
		if p.PID != pid {
			muNuevaCola.Lock()
			nuevaCola = append(nuevaCola, p)
			muNuevaCola.Unlock()
		}
	}
	return nuevaCola
}

//-----------------------------------------------
//-------------------DUMP_MEMORY-----------------
//-----------------------------------------------

func HandlerSyscallDumpInternal(proceso *PCB, ipCPU string, puertoCPU string, pc int) {
	pid := proceso.PID
	claveCPU := fmt.Sprintf("%s:%s", ipCPU, puertoCPU)

	log.Printf(" [Syscall DUMP] Iniciada para PID=%d", pid)

	// Cambiar a estado BLOCKED mientras espera el dump
	muCambiarEstado.Lock()
	proceso.CambiarEstado("BLOCKED")
	muCambiarEstado.Unlock()

	// Quitar de ProcesosEnEjecucion
	muProcesosEnEjecucion.Lock()
	delete(ProcesosEnEjecucion, claveCPU)
	muProcesosEnEjecucion.Unlock()

	// Devolver token global
	select {
	case CPUsDisponibles <- struct{}{}:
		log.Printf(" Token devuelto a CPUsDisponibles (DUMP)")
	default:
		log.Printf(" CPUsDisponibles ya estaba lleno (DUMP)")
	}

	// Liberar token por CPU específica
	if sem, ok := globals.EstadoCPUs[claveCPU]; ok {
		select {
		case sem <- struct{}{}:
			log.Printf(" CPU %s liberada correctamente (DUMP)", claveCPU)
		default:
			log.Printf(" CPU %s ya estaba libre (DUMP)", claveCPU)
		}
	}

	// Ahora pedir el dump a Memoria (bloqueante hasta respuesta)
	log.Printf("➡️ Solicitando dump a Memoria para PID %d", pid)
	ok := SolicitarDumpEnMemoria(pid)
	if !ok {
		// En caso de error → mandar a EXIT
		log.Printf(" Error al hacer dump en Memoria. PID %d va a EXIT", pid)
		muCambiarEstado.Lock()
		proceso.CambiarEstado("EXIT")
		muCambiarEstado.Unlock()
		LogFinProceso(proceso.PID)
		NotificarFinProcesoAMemoria(proceso.PID)
		return
	}

	//  Caso OK → avanzar PC para no reejecutar el dump
	proceso.PC++

	// Desbloquear y pasar a READY
	muCambiarEstado.Lock()
	proceso.CambiarEstado("READY")
	muCambiarEstado.Unlock()

	// Encolarlo en READY
	muColaReady.Lock()
	ColaReady = append(ColaReady, proceso)
	muColaReady.Unlock()
	select {
	case CanalReady <- struct{}{}:
		// Aviso si estaba vacío
	default:
		// No hago nada si ya estaba con señal pendiente
	}

	log.Printf(" Dump completado. Proceso PID %d vuelto a READY", pid)
}

func SolicitarDumpEnMemoria(pid int) bool {
	url := fmt.Sprintf("http://%s:%d/DUMP_MEMORY", globals.ConfigGlobal.IPMemoria, globals.ConfigGlobal.PuertoMemoria)

	// Armar el body con el PID
	body, _ := json.Marshal(map[string]int{"pid": pid})

	// Hacer el POST
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf(" Error al pedir dump a Memoria: %v", err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf(" Memoria devolvió error al hacer dump para PID %d", pid)
		return false
	}

	log.Printf(" Dump solicitado exitosamente a Memoria para PID %d", pid)
	return true
}

func HandlerSyscallDump(w http.ResponseWriter, r *http.Request) {
	// 🔹 Decodificar el JSON recibido {"pid": ...}
	var datos struct {
		PID int `json:"pid"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	pid := datos.PID

	LogSyscall(pid, "DUMP_MEMORY")

	// 🔹 Buscar el PCB en ejecución
	var proceso *PCB
	var claveCPU string

	muProcesosEnEjecucion.Lock()
	for clave, p := range ProcesosEnEjecucion {
		if p.PID == pid {
			proceso = p
			claveCPU = clave
			break
		}
	}
	if proceso != nil {
		delete(ProcesosEnEjecucion, claveCPU)
	}
	muProcesosEnEjecucion.Unlock()

	if proceso == nil {
		http.Error(w, fmt.Sprintf("PID %d no está en ejecución", pid), http.StatusNotFound)
		log.Printf(" PID %d no encontrado en ejecución para DUMP_MEMORY", pid)
		return
	}

	//  Cambiar a BLOCKED para "esperar" el dump
	muCambiarEstado.Lock()
	proceso.CambiarEstado("BLOCKED")
	muCambiarEstado.Unlock()

	//  Liberar la CPU → devolver token global
	select {
	case CPUsDisponibles <- struct{}{}:
		log.Printf(" Token devuelto a CPUsDisponibles (DUMP)")
	default:
		log.Printf(" CPUsDisponibles ya estaba lleno (DUMP)")
	}

	//  Liberar semáforo por CPU
	if sem, ok := globals.EstadoCPUs[claveCPU]; ok {
		select {
		case sem <- struct{}{}:
			log.Printf(" CPU %s liberada correctamente (DUMP)", claveCPU)
		default:
			log.Printf(" CPU %s ya estaba libre (DUMP)", claveCPU)
		}
	}

	// 🔹 Pedir a Memoria que haga el dump
	log.Printf("➡️ Solicitando dump a Memoria para PID %d", pid)
	ok := SolicitarDumpEnMemoria(pid)

	if !ok {
		//  Caso de error → mandar a EXIT
		log.Printf(" Error al hacer dump en Memoria. PID %d va a EXIT", pid)
		muCambiarEstado.Lock()
		proceso.CambiarEstado("EXIT")
		muCambiarEstado.Unlock()
		LogFinProceso(proceso.PID)
		NotificarFinProcesoAMemoria(proceso.PID)

		// Enviar interrupción a la CPU para que corte
		ip, puerto := proceso.IP, proceso.Puerto
		EnviarInterrupcion(ip, puerto)

		http.Error(w, fmt.Sprintf("Error en dump. Proceso %d enviado a EXIT", pid), http.StatusInternalServerError)
		return
	}

	//  Caso OK → **avanzar el PC**
	proceso.PC++

	//  Desbloquear y pasar a READY
	muCambiarEstado.Lock()
	proceso.CambiarEstado("READY")
	muCambiarEstado.Unlock()

	//  Encolarlo en READY
	muColaReady.Lock()
	ColaReady = append(ColaReady, proceso)
	muColaReady.Unlock()
	select {
	case CanalReady <- struct{}{}:
		// Aviso si estaba vacío
	default:
		// No hago nada si ya estaba con señal pendiente
	}

	log.Printf(" Dump completado. Proceso PID %d vuelto a READY", pid)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Dump completado exitosamente para PID %d", pid)
}

func ManejarInitProc(w http.ResponseWriter, r *http.Request) {
	var datosMap map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&datosMap); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	archivo := fmt.Sprintf("%v", datosMap["archivo"])
	tamStr := fmt.Sprintf("%v", datosMap["tamanio"])
	tamanio, err := strconv.Atoi(tamStr)
	if err != nil {
		http.Error(w, "Tamaño inválido", http.StatusBadRequest)
		return
	}

	// Crear el nuevo PCB
	pcb := CrearPCBConDatos(ObtenerSiguientePID(), "NEW", archivo, tamanio)

	// Logs obligatorios
	LogSyscall(pcb.PID, "INIT_PROC")

	// Encolar en NEW y verificar si estaba vacía antes
	muColaNew.Lock()
	estabaVacia := len(ColaNew) == 0
	ColaNew = append(ColaNew, pcb)
	muColaNew.Unlock()

	// Notificar al planificador solo si estaba vacía
	if estabaVacia {
		CanalNew <- struct{}{}
	}

	LogCreacionProceso(pcb.PID)

	w.WriteHeader(http.StatusOK)
}

/*
func manejarDevolucionDeCPU(proceso *PCB, tiempoReal int) {
	alpha := globals.ConfigGlobal.Alpha

	proceso.UltimaRafagaReal = tiempoReal
	proceso.EstimadoRafaga = alpha*float64(tiempoReal) + (1-alpha)*proceso.EstimadoRafaga

	log.Printf("Estimación actualizada - PID=%d: T_real=%d, nueva estimación=%.2f (α=%.2f)",
		proceso.PID, tiempoReal, proceso.EstimadoRafaga, alpha)
	if tiempoReal <= 0 {
		log.Printf(" Tiempo de ráfaga inválido (PID=%d): %d", proceso.PID, tiempoReal)
		return
	}
}*/

func manejarDevolucionDeCPU(proceso *PCB, tiempoReal int) {
	if tiempoReal <= 0 {
		log.Printf(" Tiempo de ráfaga inválido (PID=%d): %d", proceso.PID, tiempoReal)
		return
	}

	alpha := globals.ConfigGlobal.Alpha

	proceso.UltimaRafagaReal = tiempoReal
	nuevaEstimacion := alpha*float64(tiempoReal) + (1-alpha)*proceso.EstimadoRafaga
	proceso.EstimadoRafaga = nuevaEstimacion

	log.Printf("Estimación actualizada - PID=%d: T_real=%dms, nueva estimación=%.2f (α=%.2f)",
		proceso.PID, tiempoReal, nuevaEstimacion, alpha)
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

// -----------------------------------------------------------------------------
// Mediano plazo
// -----------------------------------------------------------------------------

func iniciarTimerSuspension(p *PCB) {
	duracion := time.Duration(globals.ConfigGlobal.SuspensionTime) * time.Millisecond
	timer := time.NewTimer(duracion)

	// Creamos el canal de cancelación si no existe
	if p.CancelarSuspension == nil {
		p.CancelarSuspension = make(chan struct{})
	}
	fmt.Printf("--------------PRINT PRUEBA 0--------------")

	go func() {
		fmt.Printf("--------------PRINT PRUEBA 1--------------")
		select {
		case <-timer.C:
			muColaBlocked.Lock()
			defer muColaBlocked.Unlock()
			fmt.Printf("--------------PRINT PRUEBA 2--------------")
			// Timer terminó → suspender si sigue en BLOCKED
			for i, pcb := range ColaBlocked {
				if pcb.PID == p.PID {
					fmt.Println(" Encontré el PID en la cola")
					if pcb.EstadoActual == "BLOCKED" {
						fmt.Println("Está en BLOCKED, entro al if")
					} else {
						fmt.Printf("Pero el estado es: %s\n", pcb.EstadoActual)
					}
				}
				fmt.Printf("--------------PRINT PRUEBA 3--------------")

				if pcb.PID == p.PID && pcb.EstadoActual == "BLOCKED" {
					// Sacar de BLOCKED
					muColaBlocked.Lock()
					ColaBlocked = append(ColaBlocked[:i], ColaBlocked[i+1:]...)
					muColaBlocked.Unlock()
					muCambiarEstado.Lock()
					pcb.CambiarEstado("SUSP_BLOCKED")
					muCambiarEstado.Unlock()
					muColaSuspBlocked.Lock()
					ColaSuspBlocked = append(ColaSuspBlocked, pcb)
					muColaSuspBlocked.Unlock()

					log.Printf(" PID %d suspendido por timeout. Estado: SUSP.BLOCKED\n", pcb.PID)
					log.Printf(" PID %d pasó a SUSP. BLOCKED\n", pcb.PID)

					// Mover a swap
					go NotificarSuspensionAMemoria(pcb)
					// Intentar admitir procesos
					go VerificarAdmisiones()
					return
				}
			}

		case <-p.CancelarSuspension:
			// El IO terminó antes → no suspender
			log.Printf(" Timer de suspensión cancelado para PID %d", p.PID)
			timer.Stop()
			return
		}
	}()
}

func NotificarSuspensionAMemoria(p *PCB) {
	url := fmt.Sprintf("http://%s:%d/suspender", globals.ConfigGlobal.IPMemoria, globals.ConfigGlobal.PuertoMemoria)

	body, _ := json.Marshal(map[string]int{"pid": p.PID})
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf(" Error al notificar suspensión a Memoria: %v", err)
		return
	}
	defer resp.Body.Close()

	log.Printf(" Se notificó a Memoria la suspensión del PID %d", p.PID)

}

func NotificarFinProcesoAMemoria(pid int) {
	log.Printf(" Notificando fin de PID %d a Memoria", pid)

	url := fmt.Sprintf("http://%s:%d/finalizar", globals.ConfigGlobal.IPMemoria, globals.ConfigGlobal.PuertoMemoria)

	body, _ := json.Marshal(map[string]int{"pid": pid})
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf(" Error al notificar fin de proceso a Memoria: %v", err)
		return
	}
	defer resp.Body.Close()
	body, _ = io.ReadAll(resp.Body)
	log.Printf(" Respuesta de memoria al finalizar PID %d: %s", pid, string(body))

	log.Printf("  Se notificó a Memoria la finalización del PID %d", pid)

}

func VerificarAdmisiones() {
	//muColas.Lock()
	//defer muColas.Unlock()

	// Primero SUSP.READY
	for len(ColaSuspReady) > 0 && HayMemoriaDisponible() {
		muColaSuspReady.Lock()
		p := ColaSuspReady[0]
		ColaSuspReady = ColaSuspReady[1:]
		muColaSuspReady.Unlock()
		if TraerDeSwapAMemoria(p) {
			if p.EstadoActual != "EXIT" {
				muCambiarEstado.Lock()
				p.CambiarEstado("READY")
				muCambiarEstado.Unlock()
				//ColaReady = append(ColaReady, p)
				//CanalReady <- struct{}{}
				reencolarSiCorresponde(p)
				log.Printf(" Proceso PID %d volvió a memoria (de SUSP.READY)", p.PID)
			}
		}
	}

	// Después NEW (si no hay SUSP.READY)
	muColaNew.Lock()
	if len(ColaNew) > 0 && len(ColaSuspReady) == 0 && HayMemoriaDisponible() {
		defer muColaNew.Unlock()
		//  En vez de llamar planificarLargoPMCP() directo,
		// Mando señal para que PlanificadorLargoPlazo se encargue.
		if len(CanalNew) == 0 {
			CanalNew <- struct{}{}
			log.Println(" Señal enviada a CanalNew para admitir desde NEW")
		} else {
			log.Println(" CanalNew ya tenía señal pendiente")
		}

	}
}

func HayMemoriaDisponible() bool {
	// URL del endpoint de Memoria que responde si hay espacio
	url := fmt.Sprintf("http://%s:%d/hay_memoria", globals.ConfigGlobal.IPMemoria, globals.ConfigGlobal.PuertoMemoria)

	// Realizar la solicitud GET
	resp, err := http.Get(url)
	if err != nil {
		log.Printf(" Error al consultar disponibilidad de memoria: %v", err)
		// Por precaución, asumimos que no hay memoria
		return false
	}
	defer resp.Body.Close()

	// Leer respuesta (esperamos un JSON con {"disponible": true/false})
	var resultado struct {
		Disponible bool `json:"disponible"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&resultado); err != nil {
		log.Printf(" Error al decodificar respuesta de Memoria: %v", err)
		return false
	}

	log.Printf(" Memoria disponible: %v", resultado.Disponible)
	return resultado.Disponible
}

func TraerDeSwapAMemoria(p *PCB) bool {
	url := fmt.Sprintf("http://%s:%d/restaurar", globals.ConfigGlobal.IPMemoria, globals.ConfigGlobal.PuertoMemoria)

	body, _ := json.Marshal(map[string]int{"pid": p.PID})
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Error al traer proceso PID %d de SWAP: %v", p.PID, err)
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

func CargarEnMemoria(p *PCB) bool {
	url := fmt.Sprintf("http://%s:%d/des_suspender", globals.ConfigGlobal.IPMemoria, globals.ConfigGlobal.PuertoMemoria)

	body, _ := json.Marshal(map[string]int{"pid": p.PID})
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf(" Error al pedir /des_suspender para PID %d: %v", p.PID, err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf(" Memoria devolvió error al cargar PID %d (status %d)", p.PID, resp.StatusCode)
		return false
	}

	log.Printf(" Proceso PID %d cargado exitosamente desde SWAP (/des_suspender)", p.PID)
	return true
}
