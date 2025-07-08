package main

import (
	"bytes"
	"encoding/json"
	"fmt"

	//"time"

	//"io"
	"log"
	"net/http"
	"os"
	"strings"

	"strconv"

	"github.com/sisoputnfrba/tp-golang/cpu/globals"
	"github.com/sisoputnfrba/tp-golang/cpu/logger"
	"github.com/sisoputnfrba/tp-golang/cpu/utils"
)

var idCPU string

// Esta función maneja solicitudes en /handshake
func manejarHandshake(respuesta http.ResponseWriter, solicitud *http.Request) {
	fmt.Fprintln(respuesta, "Hola, soy la CPU ")
}

var puertoCPU int

func notificarFinEjecucionConPC(pid int, motivo string, pc int, operandos []string) {

	fmt.Printf("Antessssssss")
	url := "http://localhost:8001/cpu_finalizo"

	var datos struct {
		PID         int    `json:"pid"`
		Motivo      string `json:"motivo"`
		PC          int    `json:"pc"`
		CPU         string `json:"cpu"`
		Puerto      string `json:"puerto"`
		Dispositivo string `json:"dispositivo"` //Prueba
		Tiempo      int    `json:"tiempo"`      //Prueba
	}
	datos.Motivo = motivo
	datos.PID = pid
	datos.PC = pc
	datos.Puerto = strconv.Itoa(puertoCPU)
	datos.CPU = idCPU
	if motivo == "IO" {
		datos.Dispositivo = operandos[0]
		logger.Debugf("Ejecutando I/O con dispositivo: %s", datos.Dispositivo)
		num, err := strconv.Atoi(operandos[1])
		if err != nil {
			fmt.Println("Error:", err)
		}
		datos.Tiempo = num
		logger.Debugf("Ejecutando I/O con tiempo: %s", datos.Tiempo)
	}

	jsonData, _ := json.Marshal(datos)
	http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	fmt.Printf("datos que estamos ingresando haci el Kernel:  %v", datos)
}

func manejarExec(w http.ResponseWriter, r *http.Request) {
	var tempPCB utils.PCB
	if err := json.NewDecoder(r.Body).Decode(&tempPCB); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	pcb := &tempPCB // puntero al PCB original

	fmt.Printf("[CPU] Recibido PCB: PID=%d, IP=%s, Puerto=%d\n", pcb.PID, pcb.IP, pcb.Puerto)

	logger.Logger.Info("Recibí proceso para ejecutar", "PID", pcb.PID, "PC", pcb.PC)

	memoriaURL := "http://127.0.0.1:8002"
	kernelURL := "http://127.0.0.1:8001"

	for {
		// 1. FETCH
		logger.Infof("## PID: %d - FETCH - Program Counter: %d", pcb.PID, pcb.PC)
		fmt.Printf("[CPU] --> Solicitando instrucción para PID=%d, PC=%d\n", pcb.PID, pcb.PC)
		instrStr, err := utils.FetchInstruction(pcb.PID, pcb.PC, memoriaURL)
		if err != nil {
			logger.Logger.Error("Fetch falló", "PID", pcb.PID, "PC", pcb.PC, "error", err)
			http.Error(w, "Error en fetch", http.StatusInternalServerError)
			return
		}

		// 2. Decode
		instr := utils.Decode(instrStr)
		logger.Logger.Info("Instrucción obtenida", "Nombre", instr.Nombre, "Operandos", instr.Operandos)
		logger.Infof("## PID: %d - Ejecutando: %s - %s", pcb.PID, instr.Nombre, strings.Join(instr.Operandos, " "))

		// 3. Execute
		//utils.Execute(instr, pcb.PID, pcb.IP, pcb.Puerto, pcb.PC, pcb)
		fmt.Printf("Ejecutando instrucción para PID %d: %s\n", pcb.PID, instr.Nombre)
		//func Execute(instr Instruccion, pid int, ip string, puerto int, pc int)
		/*
			pid := pcb.PID
			ip := pcb.IP
			puerto := pcb.Puerto
			pc := pcb.PC
		*/
		fmt.Println("Al entrar en Execute, la instrucción es:", instr.Nombre)

		switch instr.Nombre {
		case "EXIT":
			logger.Debugf("Ejecutando EXIT")
			/*
				data := map[string]interface{}{
					"pid":    pid,
					"ip":     ip,
					"puerto": puerto,
					"pc":     pc,
					"motivo": "EXIT",
				}
			*/
			// Tengo que MANDAR
			notificarFinEjecucionConPC(pcb.PID, "EXIT", pcb.PC, nil)
			//enviarAlKernel(data)
			return

		case "NO_OP", "NOOP":
			logger.Debugf("Ejecutando NO_OP")
			/*data := map[string]interface{}{
				"pid":    pid,
				"ip":     ip,
				"puerto": puerto,
				"pc":     pc,
				"motivo": "NOOP",
			}
			*/
			// Check Interrupt
			interrumpido, err := utils.CheckInterrupt(pcb.PID, kernelURL)
			if err != nil {
				logger.Logger.Error("Error al verificar interrupción", "error", err)
			}
			if interrumpido {
				logger.Logger.Info("Proceso interrumpido", "PID", pcb.PID)
				logger.Infof("## Llega interrupción al puerto Interrupt")
				notificarFinEjecucionConPC(pcb.PID, "INTERRUPCION", pcb.PC, nil)
				return
			}
			pcb.PC++

			//time.Sleep(3 * time.Second) // No usar timeSleep, a futuro cambiar
			//Tengo que MANDAR
			notificarFinEjecucionConPC(pcb.PID, "NOOP", pcb.PC, nil)
			//enviarAlKernel(data)

			//return //En la otra versión tenía return. Está en duda

		case "I/O", "IO":
			if len(instr.Operandos) < 2 {
				logger.Debugf("Instrucción IO sin operandos suficientes")
				return
			}

			dispositivo := instr.Operandos[0]
			tiempo, err := strconv.Atoi(instr.Operandos[1])
			if err != nil {
				logger.Logger.Error("Tiempo inválido en instrucción IO", "valor", instr.Operandos[1])
				return
			}

			logger.Debugf("Ejecutando I/O con dispositivo: %s", dispositivo)
			logger.Debugf("Ejecutando I/O con tiempo: %d", tiempo)

			pcb.PC++
			notificarFinEjecucionConPC(pcb.PID, "IO", pcb.PC, instr.Operandos)
			return

		case "READ":
			if len(instr.Operandos) < 2 {
				logger.Logger.Error("Instrucción READ mal formada", "operandos", instr.Operandos)
				break
			}
			direccionLogica, _ := strconv.Atoi(instr.Operandos[0])
			tamanio, _ := strconv.Atoi(instr.Operandos[1])
			direccionFisica, err := TraducirDireccion(pcb.PID, direccionLogica)
			if err != nil {
				logger.Logger.Error("Error en traducción para READ", "error", err)
				break
			}
			url := fmt.Sprintf("%s/leer?pid=%d&direccion=%d&tamanio=%d", memoriaURL, pcb.PID, direccionFisica, tamanio)
			resp, err := http.Get(url)
			if err != nil {
				logger.Logger.Error("Error al hacer GET a Memoria en READ", "error", err)
				break
			}
			defer resp.Body.Close()
			var resultado struct {
				Valor string `json:"valor"`
			}
			json.NewDecoder(resp.Body).Decode(&resultado)
			logger.Debugf("READ - PID: %d - Dir. lógica: %d, Tamaño: %s", pcb.PC, direccionLogica, tamanio)
			logger.Debugf("READ - Dir. física traducida: %d", direccionFisica)
			logger.Debugf("READ - Valor recibido: %s", resultado.Valor)
			pcb.PC++
			// Check Interrupt
			interrumpido, err := utils.CheckInterrupt(pcb.PID, kernelURL)
			if err != nil {
				logger.Logger.Error("Error al verificar interrupción", "error", err)
			}
			if interrumpido {
				logger.Logger.Info("Proceso interrumpido", "PID", pcb.PID)
				logger.Infof("## Llega interrupción al puerto Interrupt")
				notificarFinEjecucionConPC(pcb.PID, "INTERRUPCION", pcb.PC, nil)
				return
			}

		case "WRITE":
			if len(instr.Operandos) < 2 {
				logger.Logger.Error("Instrucción WRITE mal formada", "operandos", instr.Operandos)
				break
			}

			direccionLogica, _ := strconv.Atoi(instr.Operandos[0])
			valor := instr.Operandos[1]

			direccionFisica, err := TraducirDireccion(pcb.PID, direccionLogica)
			if err != nil {
				logger.Logger.Error("Error en traducción para WRITE", "error", err)
				break
			}

			url := fmt.Sprintf("%s/escribir", memoriaURL)
			cuerpo := map[string]interface{}{
				"pid":       pcb.PID,
				"direccion": direccionFisica,
				"valor":     valor,
			}
			jsonData, _ := json.Marshal(cuerpo)
			resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
			if err != nil {
				logger.Logger.Error("Error al hacer POST a Memoria en WRITE", "error", err)
				break
			}
			defer resp.Body.Close()

			// Logs
			logger.Debugf("WRITE - PID: %d - Dir. lógica: %d, Valor: %s", pcb.PID, direccionLogica, valor)
			logger.Debugf("WRITE - Dir. física traducida: %d", direccionFisica)
			logger.Debugf("WRITE - POST enviado a Memoria en %s", url)

			pagina := direccionLogica / 256
			logger.Debugf("WRITE - Página %d almacenada en caché para PID %d", pagina, pcb.PID)

			pcb.PC++
			// Check Interrupt
			interrumpido, err := utils.CheckInterrupt(pcb.PID, kernelURL)
			if err != nil {
				logger.Logger.Error("Error al verificar interrupción", "error", err)
			}
			if interrumpido {
				logger.Logger.Info("Proceso interrumpido", "PID", pcb.PID)
				logger.Infof("## Llega interrupción al puerto Interrupt")
				notificarFinEjecucionConPC(pcb.PID, "INTERRUPCION", pcb.PC, nil)
				return
			}

		case "GOTO":
			if len(instr.Operandos) < 1 {
				logger.Logger.Error("Instrucción GOTO mal formada", "operandos", instr.Operandos)
				break
			}
			nuevoPC, _ := strconv.Atoi(instr.Operandos[0])
			pcb.PC = nuevoPC
			logger.Debugf("GOTO - Cambiando PC del PID %d a %d", pcb.PC, nuevoPC)

			// Check Interrupt
			interrumpido, err := utils.CheckInterrupt(pcb.PID, kernelURL)
			if err != nil {
				logger.Logger.Error("Error al verificar interrupción", "error", err)
			}
			if interrumpido {
				logger.Logger.Info("Proceso interrumpido", "PID", pcb.PID)
				logger.Infof("## Llega interrupción al puerto Interrupt")
				notificarFinEjecucionConPC(pcb.PID, "INTERRUPCION", pcb.PC, nil)
				return
			}

		case "DUMP":
			pcb.PC++
			notificarFinEjecucionConPC(pcb.PID, "DUMP", pcb.PC, nil)
		case "INIT_PROC":
			if len(instr.Operandos) < 2 {
				logger.Logger.Error("INIT_PROC mal formada", "operandos", instr.Operandos)
				break
			}

			archivo := instr.Operandos[0]
			tamanio := instr.Operandos[1]

			// Log informativo (sin PID, todavía no existe)
			logger.Infof("Solicitando creación de proceso: INIT_PROC archivo=%s tamaño=%s", archivo, tamanio)

			// Armar JSON para el endpoint nuevo del Kernel
			data := map[string]interface{}{
				"archivo": archivo,
				"tamanio": tamanio,
			}

			url := "http://127.0.0.1:8001/creando_con_init_proc"
			jsonData, _ := json.Marshal(data)
			http.Post(url, "application/json", bytes.NewBuffer(jsonData))

			pcb.PC++
		default:
			logger.Debugf("Instrucción no reconocida: %s", instr.Nombre)
		}

	}
}

// Creo que nunca se llama a manejarInstruccion
/*
func manejarInstruccion(w http.ResponseWriter, r *http.Request) {
	var pcb utils.PCB
	if err := json.NewDecoder(r.Body).Decode(&pcb); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error leyendo el cuerpo", http.StatusBadRequest)
		return
	}

	linea := string(body)
	logger.Logger.Info("Instrucción recibida", "linea", linea)

	instr := utils.Decode(linea)
	fmt.Println("ENTRO A MANEJAR INSTRUCCION") //Prueba
	utils.Execute(instr, pcb.PID, pcb.IP, pcb.Puerto, pcb.PC)

	fmt.Fprintln(w, "Instrucción procesada correctamente")
}
*/
func main() {

	//para q cargue su ip y puerto al kernel

	go func() {
		err := utils.HacerHandshakeConKernel("CPU", "127.0.0.1", 8004)
		if err != nil {
			logger.Logger.Error("No se pudo hacer handshake con el Kernel", "error", err)
		}
	}()

	if len(os.Args) < 2 {
		log.Fatal("Debe pasar el ID de la CPU como argumento ")
	}
	idCPU = os.Args[1]

	logger.InitLogger("DEBUG")

	config := utils.CargarConfig("cpu/config.json")
	globals.ConfigCPU = &config

	puertoCPU = config.PuertoCPU
	logger.Logger.Info("TLB inicializada con capacidad de entradas", "Cantidad", config.EntradasTLB)

	//  Inicializar la Caché
	utils.CacheGlobal = utils.NuevaCachePaginas(config.CacheEntradas, config.CacheReemplazo)
	logger.Logger.Info("Caché inicializada", "Tamaño", config.CacheEntradas, "Algoritmo", config.CacheReemplazo)

	//  Inicializar la TLB
	utils.InitTLB(config.EntradasTLB)
	logger.Logger.Info("TLB inicializada", "Entradas", config.EntradasTLB)

	// Realizar handshake con el Kernel
	handshake := map[string]interface{}{
		"modulo": "CPU",
		"ip":     "127.0.0.1",
		"puerto": puertoCPU,
		"id":     idCPU,
	}
	jsonData, _ := json.Marshal(handshake)
	http.Post("http://localhost:8001/handshake", "application/json", bytes.NewBuffer(jsonData))

	http.HandleFunc("/handshake", manejarHandshake)
	// http.HandleFunc("/instruccion", manejarInstruccion) //Creo que nunca se usa //Prueba
	http.HandleFunc("/exec", manejarExec)

	fmt.Println("CPU escuchando en el puerto 8004...")
	if err := http.ListenAndServe(":8004", nil); err != nil {
		log.Fatal("No se pudo iniciar el servidor CPU: ", err)
	}
}
