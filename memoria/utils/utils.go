package utils

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"log/slog"
	"math"
	"net/http"
	"os"
	"strings"
	"time"
)

// =============================
// VARIABLES GLOBALES
// =============================

var config Config
var swapIndex = make(map[int]int)
var InstruccionesPorProceso = make(map[int][]string)
var EspacioUsuario []byte
var PageTables = make(map[int]*TablaDePaginas)
var metricasPorPID = make(map[int]*Metricas)
var processMemoryMap = make(map[int]*ProcesoMemoria)

//var tamañoPorPID = make(map[int]int)
//var espacioLibre int

// =============================
// ESTRUCTURAS
// =============================

type Config struct {
	PortMemory      int    `json:"puerto_memoria"`
	IPMemory        string `json:"ip_memoria"`
	TamanioMemoria  int    `json:"tamanio_de_memoria"`
	PageSize        int    `json:"page_size"`
	EntriesPerPage  int    `json:"entries_per_page"`
	NumberOfLevels  int    `json:"number_of_levels"`
	MemoryDelay     int    `json:"memory_delay"`
	SwapfilePath    string `json:"swapfile_path"`
	SwapDelay       int    `json:"swap_delay"`
	LogLevel        string `json:"log_level"`
	DumpPath        string `json:"dump_path"`
	ScriptsPath     string `json:"scripts_path"`
	IPKernel        string `json:"ip_kernel"`
	PuertoKernel    int    `json:"puerto_kernel"`
	RetardoAccesoTP int    `json:"retardo_acceso_tp"`
}
type respuestaDisponibilidad struct {
	Disponible bool `json:"disponible"`
}
type EntradaPagina struct {
	Frame    int
	Presente bool
}

// Tabla de paginas con niveles
type TablaDePaginas struct {
	Nivel     int
	Entradas  map[int]*EntradaPagina  // índice -> entrada
	SubTablas map[int]*TablaDePaginas // para niveles intermedios
}

// Para métricas por proceso
type Metricas struct {
	AccesosTP     int
	Instrucciones int
	SwapIn        int
	SwapOut       int
	Lecturas      int
	Escrituras    int
}

// ProcesoParaMemoria es la estructura recibida por /init
type ProcesoParaMemoria struct {
	PID     int    `json:"pid"`
	Tamanio int    `json:"tamanio"`
	Archivo string `json:"archivo"`
}
type ProcesoMemoria struct {
	PID           int
	TablasPaginas *TablaDePaginas
	MemoryMap     []byte
	SwapMap       map[int]int
	Metricas      Metricas
	Estado        string
}

// Estructura para manejar solicitudes de lectura de memoria
type LecturaMemoria struct {
	Direccion int `json:"direccion"` //FISICA
	PID       int `json:"pid"`
	Tamanio   int `json:"tamanio"`
}

// Estructura para manejar solicitudes de escritura de memoria
type EscrituraMemoria struct {
	PID       int    `json:"pid"`
	Direccion int    `json:"direccion"` // FÍSICA
	Tamanio   int    `json:"tamanio"`
	Contenido string `json:"contenido"`
}

// FetchRequest representa una solicitud de instrucción
type FetchRequest struct {
	PID int `json:"pid"`
	PC  int `json:"pc"`
}

// =============================
// HANDLERS HTTP
// =============================

func HandlerInit(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		PID     int    `json:"pid"`
		Tamano  int    `json:"tamanio"` // campo que el Kernel debe enviar
		Archivo string `json:"archivo"` // ruta al archivo que Memoria debe leer
	}
	fmt.Printf("--------------llego algo---------------------------")
	// Leer el body para debug (opcional)
	body, _ := io.ReadAll(r.Body)
	log.Println("Body recibido en /init:", string(body))
	r.Body = io.NopCloser(bytes.NewBuffer(body)) // para poder volver a leerlo

	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		log.Printf("Error al parsear JSON: %v", err)
		return
	}
	log.Printf("[INIT DEBUG] Recibido PID=%d, Tamaño=%d, Archivo=%s", req.PID, req.Tamano, req.Archivo)

	if req.Tamano <= 0 {
		http.Error(w, "Tamaño inválido (debe ser mayor a 0)", http.StatusBadRequest)
		Logger.Warn("Intento de crear proceso con tamaño inválido", slog.Int("PID", req.PID), slog.Int("Tamaño", req.Tamano))
		return
	}

	// Verificar si el PID ya fue inicializado
	if _, existe := PageTables[req.PID]; existe {
		http.Error(w, fmt.Sprintf("PID %d ya existe", req.PID), http.StatusBadRequest)
		Logger.Warn("Intento de inicializar PID duplicado", slog.Int("PID", req.PID))
		return
	}

	// 🟠 LOG #2: Estado actual de memoria
	log.Printf("[INIT DEBUG] Tamaño de página: %d", config.PageSize)

	log.Printf("🔧 Proceso recibido - PID: %d, Tamaño: %d, Archivo: %s", req.PID, req.Tamano, req.Archivo)
	Logger.Info(fmt.Sprintf("## PID: %d - Proceso Creado - Tamaño: %d", req.PID, req.Tamano))

	// Leer el archivo de instrucciones
	datos, err := os.ReadFile(req.Archivo)
	if err != nil {
		http.Error(w, "Error al leer el archivo", http.StatusInternalServerError)
		log.Printf("No se pudo leer el archivo: %v", err)
		return
	}

	instrucciones := strings.Split(string(datos), "\n")
	InstruccionesPorProceso[req.PID] = instrucciones

	log.Printf("Instrucciones cargadas para PID %d: %v", req.PID, instrucciones)

	paginasNecesarias := int(math.Ceil(float64(req.Tamano) / float64(config.PageSize)))
	tabla := crearTablasParaProceso(req.PID, paginasNecesarias)
	PageTables[req.PID] = tabla
	metricasPorPID[req.PID] = &Metricas{}

	// Almacenar info del proceso
	processMemoryMap[req.PID] = &ProcesoMemoria{
		PID:           req.PID,
		TablasPaginas: tabla,
		MemoryMap:     make([]byte, paginasNecesarias*config.PageSize),
		SwapMap:       make(map[int]int),
		Metricas:      Metricas{},
		Estado:        "activo",
	}

	// Confirmación al Kernel
	w.Header().Set("Content-Type", "application/json")
	// ⚠️ En entrega final, cambiar esta respuesta por: w.Write([]byte("OK"))
	json.NewEncoder(w).Encode(map[string]string{
		"mensaje": fmt.Sprintf("Proceso PID %d aceptado", req.PID),
	})

	// Log dinámico de frames ocupados
	var framesOcupados []int
	ocupados := make(map[int]bool)
	for _, tabla := range PageTables {
		frames := recolectarFrames(tabla)
		for _, f := range frames {
			if !ocupados[f] {
				framesOcupados = append(framesOcupados, f)
				ocupados[f] = true
			}
		}
	}
	log.Printf("[INIT DEBUG] Frames ocupados actualmente: %v", framesOcupados)

}

// Handler para /handshake
func HandlerHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy la Memoria")
	log.Println(" Handshake realizado con otro módulo")
}

// Handler para /lectura
func HandlerLectura(w http.ResponseWriter, r *http.Request) {
	var pedido LecturaMemoria
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		http.Error(w, "Error al decodificar el JSON", http.StatusBadRequest)
		return
	}
	if pedido.Tamanio <= 0 {
		http.Error(w, "Tamaño inválido", http.StatusBadRequest)
		return
	}
	if pedido.Direccion < 0 || pedido.Direccion+pedido.Tamanio > len(EspacioUsuario) {
		http.Error(w, "Dirección fuera de rango", http.StatusBadRequest)
		return
	}

	valores := make([]byte, pedido.Tamanio)
	copy(valores, EspacioUsuario[pedido.Direccion:pedido.Direccion+pedido.Tamanio])

	// Métricas
	if m, ok := metricasPorPID[pedido.PID]; ok {
		m.Lecturas++
	}

	time.Sleep(time.Duration(config.MemoryDelay) * time.Millisecond)

	Logger.Info(fmt.Sprintf("## PID: %d - Lectura - Dir. Física: %d - Tamaño: %d", pedido.PID, pedido.Direccion, pedido.Tamanio))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"direccion_fisica": pedido.Direccion,
		"valor":            string(valores),
	})

}

// Handler para /escritura
func HandlerEscritura(w http.ResponseWriter, r *http.Request) {
	var req EscrituraMemoria

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Formato inválido", http.StatusBadRequest)
		return
	}

	if req.Direccion < 0 || req.Direccion+req.Tamanio > len(EspacioUsuario) {
		http.Error(w, "Overflow de memoria", http.StatusBadRequest)
		return
	}

	contenido := make([]byte, req.Tamanio)
	copy(contenido, []byte(req.Contenido))

	copy(EspacioUsuario[req.Direccion:req.Direccion+req.Tamanio], contenido)

	if m, ok := metricasPorPID[req.PID]; ok {
		m.Escrituras++
	}

	time.Sleep(time.Duration(config.MemoryDelay) * time.Millisecond)

	Logger.Info(fmt.Sprintf("## PID: %d - Escritura - Dir. Física: %d - Tamaño: %d", req.PID, req.Direccion, req.Tamanio))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"resultado": "OK",
	})
}

// Handler para /fetch devuelve una instrucción según PID y PC
func HandlerFetch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID int `json:"pid"`
		PC  int `json:"pc"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	instrucciones, existe := InstruccionesPorProceso[req.PID]
	if !existe || req.PC < 0 || req.PC >= len(instrucciones) {
		http.Error(w, "Instrucción no encontrada", http.StatusNotFound)
		return
	}

	instruccion := instrucciones[req.PC]
	Logger.Info(fmt.Sprintf("## PID: %d - Obtener instrucción: %d - Instrucción: %s", req.PID, req.PC, instruccion))
	if m, ok := metricasPorPID[req.PID]; ok {
		m.Instrucciones++
	}

	// Respuesta clara y estándar
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"instruccion": instruccion, // ⚠️ este campo debe coincidir con el struct del CPU
	})
}

// Handler para /finalizar
func HandlerFinalizar(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		PID int `json:"pid"`
	}
	var req Request
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Error al decodificar JSON", http.StatusBadRequest)
		return
	}
	// Verificar si el PID existe antes de intentar finalizarlo
	if _, existe := PageTables[req.PID]; !existe {
		http.Error(w, fmt.Sprintf("PID %d ya fue finalizado o no existe", req.PID), http.StatusBadRequest)
		Logger.Warn("Intento de finalizar un PID inexistente", slog.Int("PID", req.PID))
		return
	}

	// Eliminar tabla de páginas
	delete(PageTables, req.PID)
	if _, ok := swapIndex[req.PID]; ok {
		delete(swapIndex, req.PID)
	}

	// 💥 LIBERAR espacio de usuario
	//espacioLibre += tamañoPorPID[req.PID]
	//delete(tamañoPorPID, req.PID)

	// Log de métricas antes de eliminar
	if m, ok := metricasPorPID[req.PID]; ok {
		Logger.Info(fmt.Sprintf("## PID: %d - Proceso Destruido - Métricas - Acc.T.Pag: %d; Inst.Sol.: %d; SWAP: %d; Mem.Prin.: %d; Lec.Mem.: %d; Esc.Mem.: %d",
			req.PID,
			m.AccesosTP,
			m.Instrucciones,
			m.SwapOut,
			m.SwapIn,
			m.Lecturas,
			m.Escrituras,
		))
		delete(metricasPorPID, req.PID)
	} else {
		Logger.Warn("Proceso finalizado sin métricas registradas",
			slog.Int("PID", req.PID),
		)
	}
	w.Write([]byte("OK"))
}

// Handler para /suspender
func HandlerSuspender(w http.ResponseWriter, r *http.Request) {
	var req struct{ PID int }
	json.NewDecoder(r.Body).Decode(&req)

	err := SuspenderProceso(req.PID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write([]byte("OK"))
}

// Handler para /restaurar
func HandlerRestaurar(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID    int `json:"pid"`
		Tamano int `json:"tamano"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	cantPaginas := (req.Tamano + config.PageSize - 1) / config.PageSize
	err := RestaurarProceso(req.PID, cantPaginas)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write([]byte("OK"))
}

// Handler para /dump
func HandlerDumpProceso(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID int `json:"pid"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	if _, ok := PageTables[req.PID]; !ok {
		http.Error(w, fmt.Sprintf("PID %d no existe en memoria", req.PID), http.StatusNotFound)
		return
	}

	err := GenerarMemoryDumpDeProceso(req.PID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error al generar dump: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"resultado": fmt.Sprintf("Dump de PID %d generado correctamente", req.PID),
	})
}
func GenerarMemoryDumpDeProceso(pid int) error {
	tabla := PageTables[pid]
	if tabla == nil {
		return fmt.Errorf("No existe tabla de páginas para PID %d", pid)
	}

	now := time.Now().Format("2006-01-02_15-04-05")
	nombreArchivo := fmt.Sprintf("%sdump_PID%d_%s.dmp", config.DumpPath, pid, now)

	err := os.MkdirAll(config.DumpPath, 0755)
	if err != nil {
		return fmt.Errorf("error creando carpeta dump: %v", err)
	}

	file, err := os.Create(nombreArchivo)
	if err != nil {
		return fmt.Errorf("error creando archivo dump: %v", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	pageSize := config.PageSize

	frames := recolectarFrames(tabla)
	if len(frames) == 0 {
		Logger.Warn(fmt.Sprintf("No se encontraron frames ocupados para PID %d", pid))
	}

	for _, frame := range frames {
		inicio := frame * pageSize
		fin := inicio + pageSize

		fmt.Fprintf(writer, "Marco #%d:\n", frame)
		datos := EspacioUsuario[inicio:fin]
		fmt.Fprintf(writer, "% X\n\n", datos)
	}

	writer.Flush()
	Logger.Info("Dump de proceso generado",
		slog.Int("PID", pid),
		slog.String("Archivo", nombreArchivo),
	)
	return nil
}

// HandlerTraducir recibe un pid y número de página, y devuelve el marco correspondiente
func HandlerTraducir(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		PID    int `json:"pid"`
		Pagina int `json:"pagina"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	// Convertimos la página a dirección lógica
	pageSize := config.PageSize
	direccionLogica := req.Pagina * pageSize

	// Usamos la función real de traducción
	direccionFisica, err := TraducirDireccionLogica(req.PID, direccionLogica)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error al traducir: %v", err), http.StatusInternalServerError)
		return
	}

	// Devolvemos solo el marco (no el offset)
	marco := direccionFisica / pageSize

	resp := map[string]int{"marco": marco}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// Handler que expone si hay memoria disponible
func HandlerHayMemoria(w http.ResponseWriter, r *http.Request) {
	// Vamos a considerar que hay memoria disponible si hay al menos 1 frame libre
	framesLibres := contarFramesLibres()
	disponible := framesLibres > 0

	resp := respuestaDisponibilidad{Disponible: disponible}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// =============================
// FUNCIONES INTERNAS
// =============================

//CARGA Y ACCESO A CONFIG

// CargarConfig lee el archivo de configuración
func CargarConfig(ruta string) error {
	data, err := os.ReadFile(ruta)
	if err != nil {
		return fmt.Errorf("error al leer el archivo de configuración: %v", err)
	}
	err = json.Unmarshal(data, &config)
	if err != nil {
		return fmt.Errorf("error al decodificar el JSON: %v", err)
	}
	log.Printf("Configuración cargada: %+v\n", config)
	return nil
}

// Devuelve la configuracion cargada
func GetConfig() Config {
	return config
}

//FUNCIONES  DE ADMINISTRACION DE ESTRUCTURAS

// Crea tablas de páginas de varios niveles
func crearTablasParaProceso(pid int, cantPaginas int) *TablaDePaginas {
	niveles := config.NumberOfLevels
	root := &TablaDePaginas{Nivel: 1, Entradas: map[int]*EntradaPagina{}, SubTablas: map[int]*TablaDePaginas{}}

	for i := 0; i < cantPaginas; i++ {
		numPagina := i
		indices := make([]int, niveles)
		for j := 0; j < niveles; j++ {
			potencia := int(math.Pow(float64(config.EntriesPerPage), float64(niveles-j-1)))
			indices[j] = (numPagina / potencia) % config.EntriesPerPage
		}

		actual := root
		for j := 0; j < niveles-1; j++ {
			if actual.SubTablas[indices[j]] == nil {
				actual.SubTablas[indices[j]] = &TablaDePaginas{
					Nivel:     actual.Nivel + 1,
					Entradas:  map[int]*EntradaPagina{},
					SubTablas: map[int]*TablaDePaginas{},
				}
			}
			actual = actual.SubTablas[indices[j]]
		}

		// Asignar marco
		frame := buscarFrameLibre()
		actual.Entradas[indices[niveles-1]] = &EntradaPagina{
			Frame:    frame,
			Presente: true,
		}
	}

	return root
}

// Busca un frame libre en memoria
func buscarFrameLibre() int {
	ocupados := make(map[int]bool)
	pageSize := config.PageSize

	// Recorremos todas las tablas para marcar los frames ya usados
	for _, tabla := range PageTables {
		marcosUsados := recolectarFrames(tabla)
		for _, frame := range marcosUsados {
			ocupados[frame] = true
		}
	}
	totalFrames := config.TamanioMemoria / pageSize
	for i := 0; i < totalFrames; i++ {
		if !ocupados[i] {
			for i := 0; i < totalFrames; i++ {
				if !ocupados[i] {
					return i
				}
			}

			return i
		}
	}

	return -1 // Esto no debería pasar si ya validaste antes
}

// Calcula cuántos frames estan disponibles
func contarFramesLibres() int {
	total := config.TamanioMemoria / config.PageSize
	ocupados := make(map[int]bool)

	for _, tabla := range PageTables {
		frames := recolectarFrames(tabla)
		for _, f := range frames {
			ocupados[f] = true
		}
	}

	return total - len(ocupados)
}

// Verifica si un frame está ocupado por algun proceso
func estaFrameOcupado(frame int) bool {
	for _, tabla := range PageTables {
		frames := recolectarFrames(tabla)
		for _, f := range frames {
			if f == frame {
				return true
			}
		}
	}
	return false
}

// Devuelve todos los marcos usados por una tabla
func recolectarFrames(tabla *TablaDePaginas) []int {
	var frames []int
	vistos := make(map[int]bool)

	var recolectar func(*TablaDePaginas)
	recolectar = func(tabla *TablaDePaginas) {
		if tabla == nil {
			return
		}

		for _, entrada := range tabla.Entradas {
			if entrada != nil && entrada.Presente {
				if !vistos[entrada.Frame] {
					frames = append(frames, entrada.Frame)
					vistos[entrada.Frame] = true
				}
			}
		}

		for _, sub := range tabla.SubTablas {
			recolectar(sub)
		}
	}

	recolectar(tabla)
	return frames
}

// TRADUCCION Y ACCESO A DIRECCIONES

// Traduccion de direccion logica a direccion fisica
func TraducirDireccionLogica(pid int, direccionLogica int) (int, error) {
	pageSize := config.PageSize
	entriesPerPage := config.EntriesPerPage
	numLevels := config.NumberOfLevels

	// Calcular número de página lógica
	numPagina := direccionLogica / pageSize
	desplazamiento := direccionLogica % pageSize

	// Extraer índices por nivel
	indices := make([]int, numLevels)
	for i := 0; i < numLevels; i++ {
		potencia := int(math.Pow(float64(entriesPerPage), float64(numLevels-i-1)))
		indices[i] = (numPagina / potencia) % entriesPerPage
	}

	tabla := PageTables[pid]
	if tabla == nil {
		return -1, fmt.Errorf("no hay tabla de páginas para PID %d", pid)
	}

	// Recorrer niveles de tablas
	for i := 0; i < numLevels-1; i++ {
		//No aclara la consigna donde sacar el retardo de acceso a tabla de paginas
		time.Sleep(time.Duration(config.RetardoAccesoTP) * time.Millisecond)
		metricasPorPID[pid].AccesosTP++

		sub := tabla.SubTablas[indices[i]]
		if sub == nil {
			return -1, fmt.Errorf("subtabla faltante en nivel %d para índice %d", i, indices[i])
		}
		Logger.Info(fmt.Sprintf("## PID: %d - Acceso a tabla de páginas - Nivel: %d - Entrada: %d", pid, i, indices[i]))
		tabla = sub
	}
	time.Sleep(time.Duration(config.RetardoAccesoTP) * time.Millisecond)
	metricasPorPID[pid].AccesosTP++
	Logger.Info(fmt.Sprintf("## PID: %d - Acceso a tabla de páginas - Nivel: %d - Entrada: %d",
		pid, numLevels-1, indices[numLevels-1]))

	if tabla.Entradas[indices[numLevels-1]] == nil {
		tabla.Entradas[indices[numLevels-1]] = &EntradaPagina{}
	}

	entradaFinal := tabla.Entradas[indices[numLevels-1]]
	frameLibre := buscarFrameLibre()
	if frameLibre == -1 {
		// No hay marcos libres → hacer SWAP OUT
		pidVictima, paginaVictima, entradaVictima := encontrarPaginaParaSwapping()
		if entradaVictima == nil {
			return -1, fmt.Errorf("no se encontró página para swap out")
		}

		marcoReemplazado := entradaVictima.Frame

		// Guardar contenido simulado
		for i := 0; i < config.PageSize; i++ {
			EspacioUsuario[marcoReemplazado*config.PageSize+i] = 0 // Simula escritura a disco
		}

		entradaVictima.Presente = false

		metricasPorPID[pidVictima].SwapOut++
		Logger.Info(fmt.Sprintf("## PID: %d - SWAP OUT - Página: %d - Marco: %d", pidVictima, paginaVictima, marcoReemplazado))

		frameLibre = marcoReemplazado

	}

	if entradaFinal == nil || !entradaFinal.Presente || entradaFinal.Frame == 0 {

		// Simular SWAP IN
		if frameLibre == -1 {
			return -1, fmt.Errorf("no hay marcos libres")
		}

		// Cargar en memoria (simulado)
		for i := 0; i < config.PageSize; i++ {
			EspacioUsuario[frameLibre*config.PageSize+i] = 0 // Simula carga desde disco
		}

		entradaFinal.Presente = true
		entradaFinal.Frame = frameLibre
		tabla.Entradas[indices[numLevels-1]] = entradaFinal
		metricasPorPID[pid].SwapIn++

		Logger.Info(fmt.Sprintf("## PID: %d - SWAP IN - Página: %d - Marco: %d", pid, indices[numLevels-1], frameLibre))
	}

	numeroMarco := entradaFinal.Frame
	direccionFisica := numeroMarco*config.PageSize + desplazamiento
	return direccionFisica, nil
}

//SWAPPING

// Busca una página válida para ser swappeada a disco, siguiendo una política simple (primera presente).
func encontrarPaginaParaSwapping() (int, int, *EntradaPagina) {
	for pid, tabla := range PageTables {
		nivelFinal := tabla
		// Ir al último nivel
		for nivelFinal.SubTablas != nil && len(nivelFinal.SubTablas) > 0 {
			nivelFinal = nivelFinal.SubTablas[0] // simplificado: primera subtabla
		}
		for i, entrada := range nivelFinal.Entradas {
			if entrada != nil && entrada.Presente {
				return pid, i, entrada
			}
		}
	}
	return -1, -1, nil
}

// Guarda los datos de una página de un proceso en el archivo de swap, a partir de un marco físico.
func EscribirEnSwap(pid int, pagina int, datos []byte) {
	file, err := os.OpenFile(config.SwapfilePath, os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		Logger.Error("Error al abrir swap", slog.String("error", err.Error()))
		return
	}
	defer file.Close()

	time.Sleep(time.Duration(config.SwapDelay) * time.Millisecond)

	_, _ = file.Write(datos)

	Logger.Info("SWAP escritura",
		slog.Int("PID", pid),
		slog.Int("Página", pagina),
		slog.Int("Tamaño", len(datos)),
	)
}

// Carga desde el archivo de swap una página previamente guardada, y la escribe en un marco físico de memoria.
func LeerDeSwap(pid int, offset int) []byte {
	file, err := os.Open(config.SwapfilePath)
	if err != nil {
		Logger.Error("Error al leer swap", slog.String("error", err.Error()))
		return []byte{}
	}
	defer file.Close()

	time.Sleep(time.Duration(config.SwapDelay) * time.Millisecond)

	buffer := make([]byte, config.PageSize)
	_, _ = file.ReadAt(buffer, int64(offset))

	Logger.Info("SWAP lectura", slog.Int("PID", pid), slog.Int("Offset", offset))
	return buffer
}

//SUSPENSION Y RESTAURACION

// Guarda el contenido del proceso en el archivo swap
func SuspenderProceso(pid int) error {
	Logger.Info("📥 Pedido de suspensión recibido",
		slog.Int("PID", pid),
	)

	tabla := PageTables[pid]
	if tabla == nil {
		return fmt.Errorf("no hay tabla de páginas para PID %d", pid)
	}

	file, err := os.OpenFile(config.SwapfilePath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	offset := len(swapIndex) * config.TamanioMemoria
	swapIndex[pid] = offset

	frames := recolectarFrames(tabla)
	// Copiar el contenido de cada marco al archivo swap
	for _, frame := range frames {
		ini := frame * config.PageSize
		fin := ini + config.PageSize
		file.Seek(int64(offset), 0)

		time.Sleep(time.Duration(config.SwapDelay) * time.Millisecond)

		_, err := file.Write(EspacioUsuario[ini:fin])
		if err != nil {
			return fmt.Errorf("error al escribir en swap: %v", err)
		}
		metricasPorPID[pid].SwapOut++
		Logger.Info("SWAP escritura",
			slog.Int("PID", pid),
			slog.Int("Frame", frame),
			slog.Int("Tamaño", config.PageSize),
		)

		offset += config.PageSize
	}

	// Liberar marcos: eliminamos la tabla
	delete(PageTables, pid)

	// Métricas
	metricasPorPID[pid].SwapOut++

	Logger.Info("Proceso suspendido y enviado a SWAP",
		slog.Int("PID", pid),
	)
	return nil
}

// Recupera el contenido desde swap y reasigna marcos
func RestaurarProceso(pid int, cantPaginas int) error {
	file, err := os.OpenFile(config.SwapfilePath, os.O_RDONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	offset, ok := swapIndex[pid]
	if !ok {
		return fmt.Errorf("no hay datos en swap para PID %d", pid)
	}

	tabla := crearTablasParaProceso(pid, cantPaginas)
	PageTables[pid] = tabla

	frames := recolectarFrames(tabla)

	for i, frame := range frames {
		dest := frame * config.PageSize
		buffer := make([]byte, config.PageSize)

		file.Seek(int64(offset+i*config.PageSize), 0)
		time.Sleep(time.Duration(config.SwapDelay) * time.Millisecond)

		_, err := file.Read(buffer)
		if err != nil {
			return fmt.Errorf("error al leer de swap: %v", err)
		}

		copy(EspacioUsuario[dest:dest+config.PageSize], buffer)

		Logger.Info("SWAP lectura",
			slog.Int("PID", pid),
			slog.Int("Frame", frame),
			slog.Int("Tamaño", config.PageSize),
		)
	}

	if _, ok := metricasPorPID[pid]; !ok {
		metricasPorPID[pid] = &Metricas{}
	}

	metricasPorPID[pid].SwapIn++
	Logger.Info("Proceso restaurado desde SWAP",
		slog.Int("PID", pid),
	)
	delete(swapIndex, pid)
	return nil
}

// HERRAMIENTAS DE DEPURACION

// Crea un volcado hexadecimal de los marcos usados
func GenerarMemoryDump() error {
	now := time.Now().Format("2006-01-02_15-04-05")
	nombreArchivo := fmt.Sprintf("%smemoria_%s.dmp", config.DumpPath, now)

	err := os.MkdirAll(config.DumpPath, 0755)
	if err != nil {
		return fmt.Errorf("error creando carpeta dump: %v", err)
	}

	file, err := os.Create(nombreArchivo)
	if err != nil {
		return fmt.Errorf("error creando archivo dump: %v", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	pageSize := config.PageSize

	totalFrames := config.TamanioMemoria / pageSize
	for frame := 0; frame < totalFrames; frame++ {
		inicio := frame * pageSize
		fin := inicio + pageSize

		// Verificar si este frame está ocupado por algún proceso
		if estaFrameOcupado(frame) {
			fmt.Fprintf(writer, "Marco #%d:\n", frame)
			datos := EspacioUsuario[inicio:fin]
			fmt.Fprintf(writer, "% X\n\n", datos) // formato hexadecimal
		}
	}

	writer.Flush()
	Logger.Info("Memory Dump generado",
		slog.String("Archivo", nombreArchivo),
	)
	return nil
}

/*
	func puedoAlmacenarHandler(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Tamanio int `json:"tamanio"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Formato inválido", http.StatusBadRequest)
			return
		}

		disponible := verificarEspacioEnMemoria(req.Tamanio) // tu función real de memoria

		resp := map[string]bool{"disponible": disponible}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}

	func verificarEspacioEnMemoria(tamanio int) bool {
		// Ejemplo: simplemente sumás páginas requeridas y ves si hay espacio
		cantPaginas := int(math.Ceil(float64(tamanio) / float64(tamanoPagina)))
		return espacioLibreEnMemoria() >= cantPaginas
	}
*/
func HandlerPuedoAlmacenar(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Tamanio int `json:"tamanio"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"disponible": false})
		return
	}

	if req.Tamanio <= 0 {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"disponible": false})
		return
	}

	// Calcular necesidad
	paginasNecesarias := int(math.Ceil(float64(req.Tamanio) / float64(config.PageSize)))
	framesDisponibles := contarFramesLibres()
	disponible := paginasNecesarias <= framesDisponibles

	log.Printf("📦 /puedo_almacenar => %d páginas pedidas, %d frames libres, resultado: %v",
		paginasNecesarias, framesDisponibles, disponible)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"disponible": disponible})
}
