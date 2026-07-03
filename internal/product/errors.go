package product

import "errors"

var (
	ErrProductNotFound      = errors.New("product not found")
	ErrProductAlreadyExists = errors.New("product already exists")
	ErrInvalidProductID     = errors.New("invalid product id")
	ErrInvalidPrice         = errors.New("price must be greater than zero")
	ErrInvalidStock         = errors.New("stock cannot be negative")
	ErrProductInactive      = errors.New("product is inactive")
)
