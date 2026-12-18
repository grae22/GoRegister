package services

import (
	"goregister/domain"
	"goregister/dto"
	"time"
)

type Payments struct {
	payments []domain.Payment
}

func NewPaymentsService() (*Payments, error) {
	return &Payments{},
		nil
}

func (s *Payments) NewPayment(
	dto dto.Payment,
) error {
	p, err := domain.NewPayment(dto)
	if err != nil {
		return err
	}

	for _, x := range s.payments {
		if p.IdempotencyId == x.IdempotencyId {
			return nil
		}
	}

	s.payments = append(s.payments, *p)

	// TODO: Persist.

	return nil
}

func (s *Payments) GetPayments(
	start time.Time,
	end time.Time,
) ([]domain.Payment, error) {
	payments := []domain.Payment{}

	// TODO: Read from datastore.

	for _, p := range s.payments {
		if p.Date.Before(start) || p.Date.After(end) {
			continue
		}

		payments = append(payments, p)
	}

	return payments, nil
}
