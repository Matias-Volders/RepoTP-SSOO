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

	logger.Logger.Warn("🚨 Entré a TraducirDireccion", "pid", pid, "pagina", pagina)

	//  Validaciones por si falta inicialización
	if utils.CacheGlobal == nil {
		logger.Logger.Error("CacheGlobal no inicializada")
		return 0, fmt.Errorf("cache no inicializada")
	}
	if utils.TLBGlobal == nil {
		logger.Logger.Error("TLBGlobal no inicializada")
		return 0, fmt.Errorf("tlb no inicializada")
	}

	// 1. Buscar en la caché de páginas
	if entrada, ok := utils.CacheGlobal.Buscar(pid, pagina); ok {
		logger.Debugf("CACHE HIT: PID=%d Página=%d", pid, pagina)
		direccionFisica := entrada.NumeroPagina*tamanioPagina + desplazamiento
		logger.Debugf("PID: %d - Dirección física (por caché): %d", pid, direccionFisica)
		return direccionFisica, nil
	}
	logger.Debugf("CACHE MISS: PID=%d Página=%d", pid, pagina)

	// 2. Buscar en la TLB
	marco, encontrado := utils.TLBGlobal.Buscar(pid, pagina)
	if encontrado {
		logger.Debugf("PID: %d - TLB HIT - Página: %d → Marco: %d", pid, pagina, marco)
	} else {
		logger.Debugf("PID: %d - TLB MISS - Página: %d", pid, pagina)

		var err error
		marco, err = ConsultarMemoria(pid, pagina)
		if err != nil {
			logger.Logger.Error("Error al consultar memoria", "PID", pid, "Página", pagina, "error", err)
			return 0, fmt.Errorf("error al consultar memoria: %w", err)
		}

		utils.TLBGlobal.Agregar(pid, pagina, marco)
	}

	// 3. Simular carga de contenido para agregar a la caché
	contenidoSimulado := make([]byte, tamanioPagina)
	victima, reemplazo := utils.CacheGlobal.Agregar(pid, pagina, contenidoSimulado)
	if reemplazo && victima.Modificada {
		logger.Debugf("PID: %d - Memory Update - Página: %d", pid, victima.NumeroPagina)
	}
	logger.Debugf("PID: %d - Cache Add - Pagina: %d", pid, pagina)

	// 4. Dirección física final
	direccionFisica := marco*tamanioPagina + desplazamiento
	logger.Debugf("PID: %d - Dirección física final: %d (Marco %d + Desplazamiento %d)", pid, direccionFisica, marco, desplazamiento)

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
