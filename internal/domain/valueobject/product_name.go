package valueobject

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var ErrInvalidProductName = errors.New("invalid product name")

const MaxProductNameLength = 150

type ProductName struct {
	value string
}

func NewProductName(value string) (ProductName, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return ProductName{}, ErrInvalidProductName
	}

	if !utf8.ValidString(value) {
		return ProductName{}, ErrInvalidProductName
	}

	if utf8.RuneCountInString(value) > MaxProductNameLength {
		return ProductName{}, ErrInvalidProductName
	}

	return ProductName{
		value: value,
	}, nil
}

func (name ProductName) String() string {
	return name.value
}
