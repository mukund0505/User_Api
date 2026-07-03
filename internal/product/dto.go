package product

import "time"

type CreateProduct struct {
	Name        string  `json:"name" validate:"required,min=2,max=100"`
	Description string  `json:"description" validate:"omitempty,min=2,max=500"`
	Brand       string  `json:"brand" validate:"required,min=2,max=100"`
	Category    string  `json:"category" validate:"required,min=2,max=100"`
	Price       float64 `json:"price" validate:"gt=0"`
	Stock       int64   `json:"stock" validate:"gte=0"`
}

type ProductResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Brand       string    `json:"brand"`
	Category    string    `json:"category"`
	Price       float64   `json:"price"`
	Stock       int64     `json:"stock"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

func ToProductResponse(p *Product) ProductResponse {
	return ProductResponse{
		ID:          p.ID.String(), // uuid.UUID.String() → "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
		Name:        p.Name,
		Description: p.Description,
		Brand:       p.Brand,
		Category:    p.Category,
		Price:       p.Price,
		Stock:       p.Stock,
		IsActive:    p.IsActive,
		CreatedAt:   p.CreatedAt,
	}
}
