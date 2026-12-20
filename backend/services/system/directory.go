package system

import (
	"os"
	"sync"
)

type DirectoryService interface {
	Make(path string) error
	Read(path string) ([]os.DirEntry, error)
	Rename(oldPath, newPath string) error
	Delete(path string) error
}

type directoryService struct {
	mu sync.Mutex
}

func NewDirectoryService() DirectoryService {
	return &directoryService{}
}

func (s *directoryService) Make(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return os.MkdirAll(path, 0o755)
}

func (s *directoryService) Read(path string) ([]os.DirEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return os.ReadDir(path)
}

func (s *directoryService) Rename(oldPath, newPath string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return os.Rename(oldPath, newPath)
}

func (s *directoryService) Delete(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return os.RemoveAll(path)
}
