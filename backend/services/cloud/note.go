package cloud

import (
	"bytes"
	"encoding/json"
	"net/http"
	"uuid"

	"tauma/backend/models"
)

type NoteService struct {
	URL string
}

func NewNoteService(url string) *NoteService {
	return &NoteService{URL: url}
}

func (s *NoteService) Create(note *models.NoteRequest) (*models.NoteResponse, error) {
	b, err := json.Marshal(&note)
	if err != nil {
		return nil, err
	}

	body := bytes.NewBuffer(b)

	req, err := http.NewRequest("POST", s.URL+"/api/v1/notes", body)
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

func (s *NoteService) GetAll(folderID *uuid.UUID) ([]models.NoteResponse, error) {
	var url string
	if folderID == nil {
		url = s.URL + "/api/v1/notes"
	} else {
		url = s.URL + "/api/v1/notes?folderId=" + folderID.String()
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

	var response []models.NoteResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return response, nil
}

func (s *NoteService) Get(id uuid.UUID) (*models.NoteResponse, error) {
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

	var response models.NoteResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return &response, nil
}

func (s *NoteService) Update(id uuid.UUID, note models.NoteRequest) error {
	b, err := json.Marshal(&note)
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

func (s *NoteService) Delete(id uuid.UUID) error {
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
