// Package cloud
package cloud

import (
	"encoding/json"
	"net/http"

	"tauma/backend/models"
)

type HealthService struct{}

func NewHealthService() *HealthService {
	return &HealthService{}
}

func (s *HealthService) HealthStatus(url string) bool {
	req, err := http.NewRequest("GET", url+"/healthz", nil)
	if err != nil {
		return false
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}

	defer resp.Body.Close()

	var response models.Health
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return false
	}

	return true
}
