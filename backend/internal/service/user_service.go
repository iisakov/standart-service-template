package service

import (
	"backend/internal/storage"
)

type UserService struct {
	storage storage.Storage
}

func NewUserService(storage storage.Storage) *UserService {
	return &UserService{
		storage: storage,
	}
}

func (s *UserService) GetUsers() {
	s.storage.GetUsers()
}
