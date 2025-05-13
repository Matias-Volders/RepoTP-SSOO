package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	//"tp-2025-1c-Con-fe-se-pasa-main/logger"
)

type FetchRequest struct {
	PID int `json:"pid"`
	PC  int `json:"pc"`
}

type FetchResponse struct {
	Instruction string `json:"instruction"`
}

// FetchInstruction se encarga de obtener la próxima instrucción del módulo Memoria
func FetchInstruction(pid int, pc int, memoriaURL string) (string, error) {
	reqBody := FetchRequest{PID: pid, PC: pc}
	bodyJson, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("error al serializar FetchRequest: %w", err)
	}

	resp, err := http.Post(memoriaURL+"/instruccion", "application/json", bytes.NewBuffer(bodyJson))
	if err != nil {
		return "", fmt.Errorf("error al hacer POST a memoria: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error al leer respuesta de memoria: %w", err)
	}

	var fetchResp FetchResponse
	if err := json.Unmarshal(respBody, &fetchResp); err != nil {
		return "", fmt.Errorf("error al parsear respuesta JSON: %w", err)
	}

	//logger.Info(fmt.Sprintf("## PID: %d - FETCH - Program Counter: %d", pid, pc))
	return fetchResp.Instruction, nil
}