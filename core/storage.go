package core

import (
	"errors"

	"github.com/brianliu-sysu/x-chain/types"
)

type Storage[T any] interface {
	Put(value T) error
	Get(hash types.Hash) (T, error)
	Delete(hash types.Hash) error
}

type MemoryStorage[T any] struct {
	db     map[types.Hash]T
	hasher Hasher[T]
}

func NewMemoryStorage[T any](hasher Hasher[T]) *MemoryStorage[T] {
	return &MemoryStorage[T]{
		db:     make(map[types.Hash]T),
		hasher: hasher,
	}
}

func (s *MemoryStorage[T]) Put(value T) error {
	hash := s.hasher.Hash(value)
	s.db[hash] = value
	return nil
}

func (s *MemoryStorage[T]) Get(hash types.Hash) (T, error) {
	value, ok := s.db[hash]
	if !ok {
		return value, errors.New("key not found")
	}
	return value, nil
}

func (s *MemoryStorage[T]) Delete(hash types.Hash) error {
	delete(s.db, hash)
	return nil
}
