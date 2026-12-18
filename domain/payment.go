package domain

import (
	"errors"
	"goregister/dto"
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
	dto dto.Payment,
) (*Payment, error) {

	if dto.IdempotencyId == "" {
		return nil, errors.New("Invalid idempotency id")
	}

	if dto.UserId == "" {
		return nil, errors.New("Invalid user")
	}

	if dto.AmountInC <= 0 {
		return nil, errors.New("Invalid amount")
	}

	if dto.Reference == "" {
		return nil, errors.New("Invalid reference")
	}

	return &Payment{
			IdempotencyId: dto.IdempotencyId,
			UserId:        dto.UserId,
			Date:          dto.Date,
			AmountInC:     dto.AmountInC,
			Reference:     dto.Reference,
			Timestamp:     time.Now(),
		},
		nil
}
