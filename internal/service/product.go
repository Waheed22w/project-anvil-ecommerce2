package service

import (
	"github.com/Waheed22w/project-anvil-ecommerce/internal/model"
	"github.com/Waheed22w/project-anvil-ecommerce/internal/repository"
)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) GetProduct(id int) (*model.Product, error) {
	return s.repo.GetByID(id)
}

func (s *ProductService) ListProducts() ([]*model.Product, error) {
	return s.repo.ListAll()
}
