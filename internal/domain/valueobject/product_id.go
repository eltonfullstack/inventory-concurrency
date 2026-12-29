package valueobject

import (
	"encoding/hex"
	"errors"
	"strings"
)

var ErrInvalidProductID = errors.New("invalid product ID")

type ProductID struct {
	value string
}

func NewProductID(value string) (ProductID, error) {
	value = strings.TrimSpace(value)

	if len(value) != 36 {
		return ProductID{}, ErrInvalidProductID
	}

	if value[8] != '-' ||
		value[13] != '-' ||
		value[18] != '-' ||
		value[23] != '-' {
		return ProductID{}, ErrInvalidProductID
	}

	normalized := strings.ReplaceAll(value, "-", "")
	if _, err := hex.DecodeString(normalized); err != nil {
		return ProductID{}, ErrInvalidProductID
	}

	return ProductID{
		value: strings.ToLower(value),
	}, nil
}

func (id ProductID) String() string {
	return id.value
}
