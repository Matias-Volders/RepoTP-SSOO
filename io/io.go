/*package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/io/globals"
	"github.com/sisoputnfrba/tp-golang/io/utils"
)

type PeticionIO struct {
	PID    int `json:"pid"`
	Tiempo int `json:"tiempo"`
}

var (
	colaIO      []PeticionIO
	procesando  bool
	tickIO      = time.NewTicker(10 * time.Millisecond)
	esperandoIO = make(chan struct{}, 1)
)

func manejarOperacionIO(w http.ResponseWriter, r *http.Request) {
	var req PeticionIO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	log.Printf("📥 Pedido de IO recibido - PID: %d, Tiempo: %d", req.PID, req.Tiempo)
	colaIO = append(colaIO, req)
	select {
	case esperandoIO <- struct{}{}:
	default:
	}
	w.WriteHeader(http.StatusOK)
}

func iniciarProcesamientoIO() {
	var tiempoRestante int
	var pidActual int

	go func() {
		for range tickIO.C {
			if procesando {
				tiempoRestante -= 10
				if tiempoRestante <= 0 {
					log.Printf("✅ ## PID: %d - Fin de IO", pidActual)
					notificarFinIO(pidActual)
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
				procesando = true
			}
		}
	}()
}

func notificarFinIO(pid int) {
	body := map[string]int{"pid": pid}
	jsonData, _ := json.Marshal(body)
	resp, err := http.Post("http://localhost:8001/fin_io", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Error notificando al Kernel: %v", err)
	} else {
		defer resp.Body.Close()
		log.Printf("📤 Notificación enviada al Kernel para PID %d", pid)
	}
}

func manejarHandshake(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hola, soy el IO")
}

func main() {
	globals.ConfigGlobal = utils.CargarConfig("io/config.json")

	http.HandleFunc("/handshake", manejarHandshake)
	http.HandleFunc("/io", manejarOperacionIO)

	go iniciarProcesamientoIO()

	go func() {
		err := utils.HacerHandshakeConKernel("IO", "127.0.0.1", 8003)
		if err != nil {
			log.Println("Error al hacer handshake con el Kernel:", err)
		}
	}()

	log.Printf("IO escuchando en %s...\n", ":8003")
	log.Fatal(http.ListenAndServe(":8003", nil))
}
*/
//validar

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/sisoputnfrba/tp-golang/io/globals"
	"github.com/sisoputnfrba/tp-golang/io/utils"
)

// aeae1
type PeticionIO struct {
	PID    int `json:"pid"`
	Tiempo int `json:"tiempo"`
}

var (
	colaIO      []PeticionIO
	procesando  bool
	tickIO      = time.NewTicker(10 * time.Millisecond)
	esperandoIO = make(chan struct{}, 1)
)

func manejarOperacionIO(w http.ResponseWriter, r *http.Request) {
	var req PeticionIO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	log.Printf("📥 Pedido de IO recibido - PID: %d, Tiempo: %d", req.PID, req.Tiempo)
	colaIO = append(colaIO, req)
	select {
	case esperandoIO <- struct{}{}:
	default:
	}
	w.WriteHeader(http.StatusOK)
}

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
					notificarFinIO(pidActual)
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
	resp, err := http.Post("http://localhost:8001/io_finalizado", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Error notificando al Kernel: %v", err)
	} else {
		defer resp.Body.Close()
		log.Printf("📤 Notificación enviada al Kernel para PID %d", pid)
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

	globals.ConfigGlobal = utils.CargarConfig("io/config.json")
	utils.InitLogger(globals.ConfigGlobal.LogLevel)

	http.HandleFunc("/handshake", manejarHandshake)
	http.HandleFunc("/io", manejarOperacionIO)
	go iniciarProcesamientoIO()

	go func() {
		err := utils.HacerHandshakeConKernel("IO", "127.0.0.1", 8003, nombreIO)
		if err != nil {
			log.Println("Error al hacer handshake con el Kernel:", err)
		}
	}()
	// Manejo de señales
	go utils.EsperarSenales(nombreIO)

	log.Printf("IO [%s] escuchando en %s...\n", nombreIO, ":8003")
	log.Fatal(http.ListenAndServe(":8003", nil))
}
