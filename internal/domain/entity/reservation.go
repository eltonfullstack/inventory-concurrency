package entity

import (
	"errors"
	"time"

	"inventory-concurrency/internal/domain/valueobject"
)

var (
	ErrInvalidReservation           = errors.New("invalid reservation")
	ErrInvalidReservationTransition = errors.New("invalid reservation transition")
)

type Reservation struct {
	id        valueobject.ReservationID
	productID valueobject.ProductID
	quantity  valueobject.Quantity
	status    valueobject.ReservationStatus
	createdAt time.Time
	updatedAt time.Time
}

func NewReservation(
	id valueobject.ReservationID,
	productID valueobject.ProductID,
	quantity valueobject.Quantity,
) (*Reservation, error) {

	if id.String() == "" ||
		productID.String() == "" ||
		quantity.IsZero() {
		return nil, ErrInvalidReservation
	}

	now := time.Now().UTC()

	return &Reservation{
		id:        id,
		productID: productID,
		quantity:  quantity,
		status:    valueobject.ReservationStatusPending,
		createdAt: now,
		updatedAt: now,
	}, nil
}

func RestoreReservation(
	id valueobject.ReservationID,
	productID valueobject.ProductID,
	quantity valueobject.Quantity,
	status valueobject.ReservationStatus,
	createdAt time.Time,
	updatedAt time.Time,
) (*Reservation, error) {

	if id.String() == "" ||
		productID.String() == "" ||
		quantity.IsZero() ||
		createdAt.IsZero() ||
		updatedAt.IsZero() {
		return nil, ErrInvalidReservation
	}

	switch status {
	case valueobject.ReservationStatusPending,
		valueobject.ReservationStatusConfirmed,
		valueobject.ReservationStatusCancelled,
		valueobject.ReservationStatusExpired:
	default:
		return nil, ErrInvalidReservation
	}

	return &Reservation{
		id:        id,
		productID: productID,
		quantity:  quantity,
		status:    status,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}, nil
}

func (r *Reservation) Confirm() error {

	if r.status != valueobject.ReservationStatusPending {
		return ErrInvalidReservationTransition
	}

	r.status = valueobject.ReservationStatusConfirmed
	r.updatedAt = time.Now().UTC()
	return nil
}

func (r *Reservation) Cancel() error {
	if r.status != valueobject.ReservationStatusPending &&
		r.status != valueobject.ReservationStatusConfirmed {
		return ErrInvalidReservationTransition
	}

	r.status = valueobject.ReservationStatusCancelled
	r.updatedAt = time.Now().UTC()
	return nil
}

func (r *Reservation) Expire() error {
	if r.status != valueobject.ReservationStatusPending {
		return ErrInvalidReservationTransition
	}

	r.status = valueobject.ReservationStatusExpired
	r.updatedAt = time.Now().UTC()
	return nil
}

func (r *Reservation) ID() valueobject.ReservationID {
	return r.id
}

func (r *Reservation) ProductID() valueobject.ProductID {
	return r.productID
}

func (r *Reservation) Quantity() valueobject.Quantity {
	return r.quantity
}

func (r *Reservation) Status() valueobject.ReservationStatus {
	return r.status
}

func (r *Reservation) CreatedAt() time.Time {
	return r.createdAt
}

func (r *Reservation) UpdatedAt() time.Time {
	return r.updatedAt
}
