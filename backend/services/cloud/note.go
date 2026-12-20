package cloud

import (
	"bytes"
	"encoding/json"
	"net/http"
	"uuid"

	"tauma/backend/models"
)

type NoteService struct{}

func NewNoteService() *NoteService {
	return &NoteService{}
}

func (s *NoteService) Create(url string, note *models.NoteRequest) (*models.NoteResponse, error) {
	b, err := json.Marshal(&note)
	if err != nil {
		return nil, err
	}

	body := bytes.NewBuffer(b)

	req, err := http.NewRequest("POST", url+"/api/v1/notes", body)
	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	var response models.NoteResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return &response, nil
}

func (s *NoteService) GetAll(url string) ([]models.NoteResponse, error) {
	req, err := http.NewRequest("GET", url+"/api/v1/notes", nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	var response []models.NoteResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return response, nil
}

func (s *NoteService) Get(url string, id uuid.UUID) (*models.NoteResponse, error) {
	req, err := http.NewRequest("GET", url+"/api/v1/notes/"+id.String(), nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	var response models.NoteResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return &response, nil
}

func (s *NoteService) Update(url string, id uuid.UUID, note models.NoteRequest) error {
	b, err := json.Marshal(&note)
	if err != nil {
		return err
	}

	body := bytes.NewBuffer(b)

	req, err := http.NewRequest("PUT", url+"/api/v1/notes/"+id.String(), body)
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

func (s *NoteService) Delete(url string, id uuid.UUID) error {
	req, err := http.NewRequest("DELETE", url+"/api/v1/notes/"+id.String(), nil)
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
