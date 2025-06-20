package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/globals"
	"github.com/sisoputnfrba/tp-golang/cpu/logger"
	"github.com/sisoputnfrba/tp-golang/cpu/utils"
)

const tamanioPagina = 256 // Provisorio

// Simula una MMU que traduce una dirección lógica en una física
func TraducirDireccion(pid int, direccionLogica int) (int, error) {
	pagina := direccionLogica / tamanioPagina // calcular número de página
	desplazamiento := direccionLogica % tamanioPagina

	// 1. Buscar en la caché de páginas
	if entrada, ok := utils.CacheGlobal.Buscar(pid, pagina); ok {
		logger.Infof("CACHE HIT: PID=%d Página=%d", pid, pagina)
		direccionFisica := entrada.NumeroPagina*tamanioPagina + desplazamiento
		return direccionFisica, nil
	}
	logger.Infof("CACHE MISS: PID=%d Página=%d", pid, pagina)

	// 2. Buscar en la TLB
	marco, encontrado := utils.TLBGlobal.Buscar(pid, pagina)
	if encontrado {
		logger.Infof("TLB HIT: PID=%d Página=%d → Marco=%d", pid, pagina, marco)
	} else {
		logger.Infof("TLB MISS: PID=%d Página=%d", pid, pagina)

		var err error
		marco, err = ConsultarMemoria(pid, pagina)
		if err != nil {
			return 0, fmt.Errorf("error al consultar memoria: %w", err)
		}

		utils.TLBGlobal.Agregar(pid, pagina, marco)
	}

	// 3. Simular carga de contenido desde Memoria para agregarlo a la caché
	contenidoSimulado := make([]byte, tamanioPagina) 
	utils.CacheGlobal.Agregar(pid, pagina, contenidoSimulado)

	direccionFisica := marco*tamanioPagina + desplazamiento
	return direccionFisica, nil
}

func ConsultarMemoria(pid int, pagina int) (int, error) {
	url := fmt.Sprintf("http://%s:%d/traducir", globals.ConfigCPU.IPMemoria, globals.ConfigCPU.PuertoMemoria)

	bodyData := map[string]int{
		"pid":    pid,
		"pagina": pagina,
	}

	jsonBody, err := json.Marshal(bodyData)
	if err != nil {
		return 0, fmt.Errorf("error al serializar petición a memoria: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return 0, fmt.Errorf("fallo la petición HTTP a memoria: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("memoria devolvió status inesperado: %d", resp.StatusCode)
	}

	var respuesta struct {
		Marco int `json:"marco"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&respuesta); err != nil {
		return 0, fmt.Errorf("error al decodificar respuesta de memoria: %w", err)
	}

	logger.Infof("Memoria devolvió marco %d para PID %d y página %d", respuesta.Marco, pid, pagina)
	return respuesta.Marco, nil
}

// Esta función se encargará de hacer el POST a Memoria:/traducir con el pid y pagina, y recibir el marco.
func ObtenerMarcoDeMemoria(pid int, pagina int) (int, error) {
	url := fmt.Sprintf("http://%s:%d/traducir", globals.ConfigCPU.IPMemoria, globals.ConfigCPU.PuertoMemoria)

	bodyData := map[string]int{
		"pid":    pid,
		"pagina": pagina,
	}
	bodyJSON, err := json.Marshal(bodyData)
	if err != nil {
		return -1, fmt.Errorf("error al serializar JSON: %v", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(bodyJSON))
	if err != nil {
		return -1, fmt.Errorf("error al hacer POST a memoria: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		return -1, fmt.Errorf("error en respuesta de memoria: %s", string(data))
	}

	var response struct {
		Marco int `json:"marco"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return -1, fmt.Errorf("error al decodificar respuesta: %v", err)
	}

	return response.Marco, nil
}
