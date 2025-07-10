package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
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
	colaIO      []PeticionIO
	procesando  bool
	tickIO      = time.NewTicker(10 * time.Millisecond)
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

func manejarHandshake(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hola, soy el IO")
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Debe ingresar el nombre del dispositivo IO como argumento: ./bin/io [nombre]")
	}
	nombreIO := os.Args[1] //a arreglar
	globals.NombreDispositivo = nombreIO
	globals.ConfigGlobal = utils.CargarConfig("io/config.json")
	utils.InitLogger(globals.ConfigGlobal.LogLevel)

	http.HandleFunc("/handshake", manejarHandshake)
	http.HandleFunc("/io", manejarOperacionIO)

	ipdelamaquina := GetOutboundIP() //Prueba
	ipcomostring := ipdelamaquina.String()
	fmt.Println("Segun esto, el ip es:", ipdelamaquina) //Prueba
	fmt.Println("Segun esto, el ip como string es:", ipcomostring)

	go iniciarProcesamientoIO()

	go func() {
		err := utils.HacerHandshakeConKernel("IO", ipcomostring, 8003, nombreIO) //Pruebo mandando ipcomostring
		if err != nil {
			log.Println("Error al hacer handshake con el Kernel:", err)
		}
	}()
	// Manejo de señales
	go utils.EsperarSenales(nombreIO, ipcomostring, globals.ConfigGlobal.PuertoIO)

	log.Printf("IO [%s] escuchando en %s...\n", nombreIO, ":8003")
	log.Fatal(http.ListenAndServe(":8003", nil))
}
