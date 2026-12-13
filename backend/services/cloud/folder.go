package cloud

import (
	"bytes"
	"encoding/json"
	"net/http"
	"uuid"

	"tauma/backend/models"
)

type FolderService struct {
	URL string
}

func NewFolderService(url string) *FolderService {
	return &FolderService{URL: url}
}

func (s *FolderService) Create(folder models.FolderRequest) (*models.FolderResponse, error) {
	b, err := json.Marshal(&folder)
	if err != nil {
		return nil, err
	}

	body := bytes.NewBuffer(b)

	req, err := http.NewRequest("POST", s.URL+"/api/v1/folders", body)
	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	var response models.FolderResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return &response, nil
}

func (s *FolderService) GetAll(parentID *uuid.UUID) ([]models.FolderResponse, error) {
	var url string
	if parentID == nil {
		url = s.URL + "/api/v1/folders"
	} else {
		url = s.URL + "/api/v1/folders?parentId=" + parentID.String()
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	var response []models.FolderResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return response, nil
}

func (s *FolderService) Get(id uuid.UUID) (*models.FolderResponse, error) {
	req, err := http.NewRequest("GET", s.URL+"/api/v1/folders/"+id.String(), nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	var response models.FolderResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return &response, nil
}

func (s *FolderService) Update(id uuid.UUID, folder models.FolderRequest) error {
	b, err := json.Marshal(&folder)
	if err != nil {
		return err
	}

	body := bytes.NewBuffer(b)

	req, err := http.NewRequest("PUT", s.URL+"/api/v1/folders/"+id.String(), body)
	if err != nil {
		return err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	return nil
}

func (s *FolderService) Delete(id uuid.UUID) error {
	req, err := http.NewRequest("DELETE", s.URL+"/api/v1/folders/"+id.String(), nil)
	if err != nil {
		return err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	return nil
}
