package valueobject

import "errors"

var ErrInvalidReservationStatus = errors.New("invalid reservation status")

type ReservationStatus string

const (
	ReservationStatusPending   = ReservationStatus("PENDING")
	ReservationStatusConfirmed = ReservationStatus("CONFIRMED")
	ReservationStatusCancelled = ReservationStatus("CANCELLED")
	ReservationStatusExpired   = ReservationStatus("EXPIRED")
)

func NewReservationStatus(value string) (ReservationStatus, error) {

	status := ReservationStatus(value)

	switch status {
	case ReservationStatusPending,
		ReservationStatusConfirmed,
		ReservationStatusCancelled,
		ReservationStatusExpired:
		return status, nil
	default:
		return "", ErrInvalidReservationStatus
	}
}

func (s ReservationStatus) String() string {
	return string(s)
}
