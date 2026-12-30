package valueobject

import (
	"encoding/hex"
	"errors"
	"strings"
)

var ErrInvalidReservationID = errors.New("invalid reservation ID")

type ReservationID struct {
	value string
}

func NewReservationID(value string) (ReservationID, error) {

	value = strings.TrimSpace(value)

	if len(value) != 36 {
		return ReservationID{}, ErrInvalidReservationID
	}

	if value[8] != '-' ||
		value[13] != '-' ||
		value[18] != '-' ||
		value[23] != '-' {
		return ReservationID{}, ErrInvalidReservationID
	}

	normalized := strings.ReplaceAll(value, "-", "")
	if _, err := hex.DecodeString(normalized); err != nil {
		return ReservationID{}, ErrInvalidReservationID
	}

	return ReservationID{
		value: strings.ToLower(value),
	}, nil
}

func (id ReservationID) String() string {
	return id.value
}
