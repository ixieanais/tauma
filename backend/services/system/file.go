// Package system
package system

import (
	"os"
	"sync"
)

type FileService interface {
	Write(path string, data []byte) error
	Read(path string) ([]byte, error)
	Save(path string, data []byte) error
	Rename(oldPath, newPath string) error
	Delete(path string) error
}

type fileService struct {
	mu sync.Mutex
}

func NewFileService() FileService {
	return &fileService{}
}

func (s *fileService) Write(path string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}

	defer func() {
		closeErr := file.Close()
		if err != nil {
			err = closeErr
		}
	}()

	_, err = file.Write(data)
	return err
}

func (s *fileService) Read(path string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return os.ReadFile(path)
}

func (s *fileService) Save(path string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return os.WriteFile(path, data, 0o644)
}

func (s *fileService) Rename(oldPath, newPath string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := os.Stat(newPath)
	if err == nil {
		return os.ErrExist
	}

	return os.Rename(oldPath, newPath)
}

func (s *fileService) Delete(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return os.Remove(path)
}
