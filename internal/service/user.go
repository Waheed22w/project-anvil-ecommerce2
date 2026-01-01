package service

import (
	"github.com/Waheed22w/project-anvil-ecommerce/internal/model"
	"github.com/Waheed22w/project-anvil-ecommerce/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(user *model.User) (int, error) {
	return s.repo.Create(user)
}

func (s *UserService) GetUser(id int) (*model.User, error) {
	return s.repo.GetByID(id)
}
