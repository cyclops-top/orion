package infra

import "sync"

type MemoryRepository struct {
	devices sync.Map
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{}
}
