package entity

import (
	"errors"
	"inventory-concurrency/internal/domain/valueobject"
	"time"
)

var (
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrInvalidProduct    = errors.New("invalid product")
)

type Product struct {
	id                valueobject.ProductID
	name              valueobject.ProductName
	availableQuantity valueobject.Quantity
	reservedQuantity  valueobject.Quantity
	createdAt         time.Time
	updatedAt         time.Time
}

func NewProduct(
	id valueobject.ProductID,
	name valueobject.ProductName,
	initialQuantity valueobject.Quantity,
) (*Product, error) {

	if id.String() == "" || name.String() == "" {
		return nil, ErrInvalidProduct
	}

	now := time.Now().UTC()

	return &Product{
		id:                id,
		name:              name,
		availableQuantity: initialQuantity,
		reservedQuantity:  valueobject.Quantity{},
		createdAt:         now,
		updatedAt:         now,
	}, nil
}

func (p *Product) Reserve(quantity valueobject.Quantity) error {

	if quantity.IsZero() {
		return ErrInvalidProduct
	}

	available, err := p.availableQuantity.Subtract(quantity)
	if err != nil {
		return ErrInsufficientStock
	}

	reserved, err := p.reservedQuantity.Add(quantity)
	if err != nil {
		return err
	}

	p.availableQuantity = available
	p.reservedQuantity = reserved
	p.updatedAt = time.Now().UTC()

	return nil
}

func (p *Product) Release(quantity valueobject.Quantity) error {

	if quantity.IsZero() {
		return ErrInvalidProduct
	}

	reserved, err := p.reservedQuantity.Subtract(quantity)
	if err != nil {
		return ErrInvalidProduct
	}

	available, err := p.availableQuantity.Add(quantity)
	if err != nil {
		return err
	}

	p.reservedQuantity = reserved
	p.availableQuantity = available
	p.updatedAt = time.Now().UTC()

	return nil
}

func RestoreProduct(
	id valueobject.ProductID,
	name valueobject.ProductName,
	availableQuantity valueobject.Quantity,
	reservedQuantity valueobject.Quantity,
	createdAt time.Time,
	updatedAt time.Time,
) (*Product, error) {

	if id.String() == "" || name.String() == "" {
		return nil, ErrInvalidProduct
	}

	if createdAt.IsZero() || updatedAt.IsZero() {
		return nil, ErrInvalidProduct
	}

	return &Product{
		id:                id,
		name:              name,
		availableQuantity: availableQuantity,
		reservedQuantity:  reservedQuantity,
		createdAt:         createdAt,
		updatedAt:         updatedAt,
	}, nil
}

func (p *Product) ID() valueobject.ProductID {
	return p.id
}

func (p *Product) Name() valueobject.ProductName {
	return p.name
}

func (p *Product) AvailableQuantity() valueobject.Quantity {
	return p.availableQuantity
}

func (p *Product) ReservedQuantity() valueobject.Quantity {
	return p.reservedQuantity
}

func (p *Product) CreatedAt() time.Time {
	return p.createdAt
}

func (p *Product) UpdatedAt() time.Time {
	return p.updatedAt
}
