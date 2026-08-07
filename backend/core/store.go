package core

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"dev-launch/models"
)

type Store struct {
	mu       sync.RWMutex
	projects []models.Project
	path     string
}

func NewStore(path string) (*Store, error) {
	s := &Store{path: path}
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &s.projects)
}

func (s *Store) save() error {
	data, err := json.MarshalIndent(s.projects, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0644)
}

func (s *Store) GetAll() []models.Project {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.projects
}

func (s *Store) GetByName(name string) (*models.Project, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i := range s.projects {
		if s.projects[i].Name == name {
			return &s.projects[i], true
		}
	}
	return nil, false
}

func (s *Store) Add(p models.Project) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.projects {
		if existing.Name == p.Name {
			return fmt.Errorf("project %q already exists", p.Name)
		}
	}
	s.projects = append(s.projects, p)
	return s.save()
}

func (s *Store) Update(name string, p models.Project) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.projects {
		if s.projects[i].Name == name {
			s.projects[i] = p
			return true, s.save()
		}
	}
	return false, nil
}

func (s *Store) Delete(name string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.projects {
		if s.projects[i].Name == name {
			s.projects = append(s.projects[:i], s.projects[i+1:]...)
			return true, s.save()
		}
	}
	return false, nil
}
