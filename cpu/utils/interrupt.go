package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func CheckInterrupt(pid int, kernelURL string) (bool, error) {
	url := fmt.Sprintf("%s/interrumpir?pid=%d", kernelURL, pid)
	resp, err := http.Get(url)
	if err != nil {
		return false, fmt.Errorf("falló la petición al Kernel para interrupción: %w", err)
	}
	defer resp.Body.Close()

	var respuesta struct {
		Interrumpir bool `json:"interrumpir"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&respuesta); err != nil {
		return false, fmt.Errorf("error al decodificar respuesta JSON de interrupción: %w", err)
	}

	return respuesta.Interrumpir, nil
}
