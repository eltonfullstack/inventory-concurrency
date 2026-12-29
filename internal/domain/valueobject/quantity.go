package valueobject

import "errors"

var ErrInvalidQuantity = errors.New("invalid quantity")

type Quantity struct {
	value int32
}

func NewQuantity(value int32) (Quantity, error) {
	if value <= 0 {
		return Quantity{}, ErrInvalidQuantity
	}

	return Quantity{
		value: value,
	}, nil
}

func (q Quantity) Value() int32 {
	return q.value
}

func (q Quantity) IsZero() bool {
	return q.value == 0
}

func (q Quantity) Add(other Quantity) (Quantity, error) {
	result := int64(q.value) + int64(other.value)

	if result > int64(^uint32(0)>>1) {
		return Quantity{}, ErrInvalidQuantity
	}

	return NewQuantity(int32(result))
}

func (q Quantity) Subtract(other Quantity) (Quantity, error) {
	if other.value > q.value {
		return Quantity{}, ErrInvalidQuantity
	}

	return NewQuantity(q.value - other.value)
}
