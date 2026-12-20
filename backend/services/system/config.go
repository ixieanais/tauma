package system

import (
	"encoding/json"
	"sync"

	"tauma/backend/models"
)

type ConfigService struct {
	mu sync.RWMutex

	filepath    string
	fileService FileService
}

func NewConfigService(filepath string, fileService FileService) *ConfigService {
	return &ConfigService{filepath: filepath, fileService: fileService}
}

func (s *ConfigService) Create() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var config models.Config

	data, err := json.Marshal(&config)
	if err != nil {
		return err
	}

	if err := s.fileService.Write(s.filepath, data); err != nil {
		return err
	}

	return nil
}

func (s *ConfigService) Get() (*models.Config, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := s.fileService.Read(s.filepath)
	if err != nil {
		return nil, err
	}

	var config models.Config

	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (s *ConfigService) Save(config *models.Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.Marshal(config)
	if err != nil {
		return err
	}

	return s.fileService.Save(s.filepath, data)
}
