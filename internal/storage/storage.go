package storage

import (
	"LO/internal/domain"
	"sync"
)

type Storage struct {
	taskStorage map[int]domain.Task
	mu          sync.RWMutex
}

func NewStorage() *Storage {
	return &Storage{
		taskStorage: make(map[int]domain.Task),
	}
}
func (s *Storage) SetTask(key int, value domain.Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.taskStorage[key] = value
}
func (s *Storage) GetTask(key int) (domain.Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.taskStorage[key]
	return val, ok
}
func (s *Storage) GetTasksByStatus(status domain.TaskStatus) ([]domain.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tasks := make([]domain.Task, 0, 10)

	for _, task := range s.taskStorage {
		if task.Status == status {
			tasks = append(tasks, task)
		}
		if len(tasks) == 10 {
			return tasks, nil
		}
	}
	return tasks, nil
}
