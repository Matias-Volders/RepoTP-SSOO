package main

import (
	//"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/sisoputnfrba/tp-golang/io/globals"
	"github.com/sisoputnfrba/tp-golang/io/utils"
)

// aeae1
type PeticionIO struct {
	PID         int    `json:"pid"`
	Dispositivo string `json:"dispositivo"`
	Tiempo      int    `json:"tiempo"`
}

var (
	colaIO []PeticionIO
	//procesando  bool
	//tickIO      = time.NewTicker(10 * time.Millisecond)
	esperandoIO = make(chan struct{}, 1)
)

// Get preferred outbound ip of this machine //Prueba
func GetOutboundIP() net.IP {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)

	return localAddr.IP
}

func manejarOperacionIO(w http.ResponseWriter, r *http.Request) {
	var req PeticionIO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	log.Printf(" Pedido de IO recibido - PID: %d, Tiempo: %d", req.PID, req.Tiempo)
	colaIO = append(colaIO, req)
	select {
	case esperandoIO <- struct{}{}:
	default:
	}
	iniciarProcesamientoIO()
	w.WriteHeader(http.StatusOK)
}

// */
/*

func manejarOperacionIO(w http.ResponseWriter, r *http.Request) {
	var req PeticionIO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	log.Printf("Pedido de IO recibido - PID: %d, Tiempo: %d", req.PID, req.Tiempo)

	go func(pid int, tiempo int) {
		log.Printf("⏳ Iniciando IO para PID %d por %dms", pid, tiempo)
		time.AfterFunc(time.Duration(tiempo)*time.Millisecond, func() {
			log.Printf("✅ IO finalizada para PID %d", pid)
			notificarFinIO(pid)
		})
	}(req.PID, req.Tiempo)

	w.WriteHeader(http.StatusOK)
}
*/
/*
func iniciarProcesamientoIO() {
	var tiempoRestante int
	var pidActual int

	go func() {
		for range tickIO.C {
			if procesando {
				tiempoRestante -= 10
				if tiempoRestante <= 0 {
					log.Printf("✅ ## PID: %d - Fin de IO", pidActual)
					utils.Logger.Info(fmt.Sprintf("## PID: %d - Fin de IO", pidActual))
					utils.NotificarFinIO(pidActual, globals.NombreDispositivo, globals.ConfigGlobal.IpIO, globals.ConfigGlobal.PuertoIO)
					procesando = false
					select {
					case esperandoIO <- struct{}{}:
					default:
					}
				}
			} else if len(colaIO) > 0 {
				actual := colaIO[0]
				colaIO = colaIO[1:]
				pidActual = actual.PID
				tiempoRestante = actual.Tiempo
				log.Printf("⏳ ## PID: %d - Inicio de IO - Tiempo: %d", actual.PID, actual.Tiempo)
				utils.Logger.Info(fmt.Sprintf("## PID: %d - Inicio de IO - Tiempo: %d", actual.PID, actual.Tiempo))
				procesando = true
			}
		}
	}()
}
*/
//Viejo
/*
func iniciarProcesamientoIO() {
	go func() {
		for {
			if len(colaIO) == 0 {
				// Espera activa con pequeño delay para no clavar CPU
				time.Sleep(10 * time.Millisecond)
				continue
			}

			actual := colaIO[0]
			colaIO = colaIO[1:]

			log.Printf("⏳ ## PID: %d - Inicio de IO - Tiempo: %d", actual.PID, actual.Tiempo)
			utils.Logger.Info(fmt.Sprintf("## PID: %d - Inicio de IO - Tiempo: %d", actual.PID, actual.Tiempo))

			// Simulamos el IO bloqueante con Sleep
			time.Sleep(time.Duration(actual.Tiempo) * time.Millisecond)

			log.Printf("✅ ## PID: %d - Fin de IO", actual.PID)
			utils.Logger.Info(fmt.Sprintf("## PID: %d - Fin de IO", actual.PID))
			utils.NotificarFinIO(actual.PID, globals.NombreDispositivo, globals.ConfigGlobal.IpIO, globals.ConfigGlobal.PuertoIO)
		}
	}()
}
*/
//Nuevo
func iniciarProcesamientoIO() {
	go func() {

		actual := colaIO[0]
		colaIO = colaIO[1:]
		log.Printf("⏳ ## PID: %d - Inicio de IO - Tiempo: %d", actual.PID, actual.Tiempo)
		utils.Logger.Info(fmt.Sprintf("## PID: %d - Inicio de IO - Tiempo: %d", actual.PID, actual.Tiempo))

		// Simulamos el IO bloqueante con Sleep
		time.Sleep(time.Duration(actual.Tiempo) * time.Millisecond)

		log.Printf("✅ ## PID: %d - Fin de IO", actual.PID)
		utils.Logger.Info(fmt.Sprintf("## PID: %d - Fin de IO", actual.PID))
		utils.NotificarFinIO(actual.PID, globals.NombreDispositivo, globals.ConfigGlobal.IpIO, globals.ConfigGlobal.PuertoIO)

	}()
}

/*
	func notificarFinIO(pid int) {
		body := map[string]int{"pid": pid}
		jsonData, _ := json.Marshal(body)
		url := fmt.Sprintf("http://%s:%d/io_finalizado", globals.ConfigGlobal.IPKernel, globals.ConfigGlobal.PuertoKernel)
		resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			log.Printf("Error notificando al Kernel: %v", err)
		} else {
			defer resp.Body.Close()
			log.Printf(" Notificación enviada al Kernel para PID %d", pid)
		}
	}
*/
func manejarHandshake(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hola, soy el IO")
}

func main() {
	if len(os.Args) < 3 {
		log.Fatal("Debe ingresar el nombre del dispositivo IO como argumento y que número de instancia IO es: ./bin/io [nombre] [instancia]")
	}
	nombreIO := os.Args[1]
	instanciaIO := os.Args[2]
	instanciaIONum, err := strconv.Atoi(instanciaIO)
	if err != nil {
		log.Fatal("Se ingresó un número de instancia no válido")
	}
	globals.NombreDispositivo = nombreIO
	globals.ConfigGlobal = utils.CargarConfig("io/config.json")
	utils.InitLogger(globals.ConfigGlobal.LogLevel)

	http.HandleFunc("/handshake", manejarHandshake)
	http.HandleFunc("/io", manejarOperacionIO)

	ipdelamaquina := GetOutboundIP() //Prueba
	ipcomostring := ipdelamaquina.String()
	fmt.Println("Segun esto, el ip es:", ipdelamaquina) //Prueba
	fmt.Println("Segun esto, el ip como string es:", ipcomostring)
	globals.ConfigGlobal.IpIO = ipcomostring
	globals.ConfigGlobal.PuertoIO += instanciaIONum

	//go iniciarProcesamientoIO()

	go func() {
		err := utils.HacerHandshakeConKernel("IO", ipcomostring, globals.ConfigGlobal.PuertoIO, nombreIO) //Pruebo mandando ipcomostring
		if err != nil {
			log.Println("Error al hacer handshake con el Kernel:", err)
		}
	}()
	// Manejo de señales
	go utils.EsperarSenales(nombreIO, ipcomostring, globals.ConfigGlobal.PuertoIO)
	puertoAEscuchar := fmt.Sprintf(":%d", globals.ConfigGlobal.PuertoIO)
	log.Printf("IO [%s] escuchando en %s...\n", nombreIO, puertoAEscuchar)
	log.Fatal(http.ListenAndServe(puertoAEscuchar, nil))
}
