package product

import (
	"context"
	"time"
)

type Service struct {
	repo           *Repository
	jwtSecret      string
	accessTokenTTL time.Duration
}

func NewService(repo *Repository, jwtSecret string, accessTokenTTL time.Duration) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret, accessTokenTTL: accessTokenTTL}
}

func (s *Service) Create(ctx context.Context, req CreateProduct) (*Product, error) {
	p := &Product{
		Name:        req.Name,
		Description: req.Description,
		Brand:       req.Brand,
		Category:    req.Category,
		Price:       req.Price,
		Stock:       req.Stock,
		IsActive:    true,
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) GetProducts(ctx context.Context, page int64, pageSize int64) ([]Product, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	skip := (page - 1) * pageSize
	return s.repo.FindAll(ctx, pageSize, skip)
}
