package system

import (
	"errors"
	"time"
	"uuid"

	"tauma/backend/models"
)

type VaultService struct {
	configService *ConfigService
}

func NewVaultService(configService *ConfigService) *VaultService {
	return &VaultService{configService: configService}
}

func (s *VaultService) Create(vaultReq *models.VaultRequest) (*models.Vault, error) {
	if vaultReq.Name == "" || vaultReq.URI == "" {
		return nil, errors.New("name and uri fields cannot be empty")
	}

	now := time.Now()

	v := models.Vault{
		ID:        uuid.NewV4(),
		Name:      vaultReq.Name,
		URI:       vaultReq.URI,
		CreatedAt: now,
		UpdatedAt: now,
	}

	config, err := s.configService.Get()
	if err != nil {
		return nil, err
	}

	config.Vaults = append(config.Vaults, v)

	if err := s.configService.Save(config); err != nil {
		return nil, err
	}

	return &v, nil
}

func (s *VaultService) GetAll() ([]models.Vault, error) {
	config, err := s.configService.Get()
	if err != nil {
		return nil, err
	}

	return config.Vaults, nil
}

func (s *VaultService) Get(id uuid.UUID) (*models.Vault, error) {
	config, err := s.configService.Get()
	if err != nil {
		return nil, err
	}

	for i := range config.Vaults {
		if config.Vaults[i].ID == id {
			return &config.Vaults[i], nil
		}
	}

	return nil, nil
}

func (s *VaultService) Update(id uuid.UUID, name string) error {
	if name == "" {
		return errors.New("name field cannot be empty")
	}

	config, err := s.configService.Get()
	if err != nil {
		return err
	}

	for i := range config.Vaults {
		if config.Vaults[i].ID == id {
			config.Vaults[i].Name = name
			config.Vaults[i].UpdatedAt = time.Now()

			return s.configService.Save(config)
		}
	}

	return errors.New("vault not found")
}

func (s *VaultService) Delete(id uuid.UUID) error {
	config, err := s.configService.Get()
	if err != nil {
		return err
	}

	for i := range config.Vaults {
		if config.Vaults[i].ID == id {
			config.Vaults = append(config.Vaults[:i], config.Vaults[i+1:]...)

			return s.configService.Save(config)
		}
	}

	return errors.New("vault not found")
}
