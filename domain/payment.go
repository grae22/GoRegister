package domain

import (
	"errors"
	"time"
)

type Payment struct {
	IdempotencyId string
	UserId        string
	Date          time.Time
	AmountInC     int
	Reference     string
	Timestamp     time.Time
}

func NewPayment(
	idempotencyId string,
	userId string,
	date time.Time,
	amountInC int,
	reference string,
) (*Payment, error) {

	if idempotencyId == "" {
		return nil, errors.New("Invalid idempotency id")
	}

	if userId == "" {
		return nil, errors.New("Invalid user")
	}

	if amountInC <= 0 {
		return nil, errors.New("Invalid amount")
	}

	if reference == "" {
		return nil, errors.New("Invalid reference")
	}

	return &Payment{
			IdempotencyId: idempotencyId,
			UserId:        userId,
			Date:          date,
			AmountInC:     amountInC,
			Reference:     reference,
			Timestamp:     time.Now(),
		},
		nil
}
