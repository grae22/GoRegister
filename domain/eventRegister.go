package domain

import (
	"errors"
	"strings"
	"time"
)

type EventRegister struct {
	IdempotencyId        string
	Date                 time.Time
	Title                string
	OrganiserId          string
	PaymentOptionsById   map[string]PaymentOption
	Entries              []*EventRegisterEntry
	AreNewEntriesAllowed bool
}

func NewEventRegister(
	idempotencyId string,
	date time.Time,
	title string,
	organiserId string,
	paymentOptionsById map[string]PaymentOption,
) (*EventRegister, error) {

	idempotencyId = strings.TrimSpace(idempotencyId)
	title = strings.TrimSpace(title)
	organiserId = strings.TrimSpace(organiserId)

	if idempotencyId == "" {
		return nil, errors.New("Invalid idempotency id")
	}

	if title == "" {
		return nil, errors.New("Invalid title")
	}

	if organiserId == "" {
		return nil, errors.New("Invalid organiser")
	}

	if len(paymentOptionsById) == 0 {
		return nil, errors.New("No payment options supplied")
	}

	r := EventRegister{
		IdempotencyId:        idempotencyId,
		Date:                 date,
		Title:                title,
		OrganiserId:          organiserId,
		Entries:              []*EventRegisterEntry{},
		AreNewEntriesAllowed: true,
		PaymentOptionsById:   paymentOptionsById,
	}

	return &r, nil
}

func (r *EventRegister) AddEntry(entry *EventRegisterEntry) error {
	if !r.AreNewEntriesAllowed {
		return errors.New("New entries not allowed")
	}

	for _, e := range r.Entries {
		if e.IdempotencyId == entry.IdempotencyId {
			return nil
		}
	}

	r.Entries = append(r.Entries, entry)

	return nil
}

func (r *EventRegister) BlockEntries() {
	r.AreNewEntriesAllowed = false
}

func (r *EventRegister) UnblockEntries() {
	r.AreNewEntriesAllowed = true
}

func (r *EventRegister) CalculateAmountDueInC() (int, error) {
	totalInC := 0

	for _, e := range r.Entries {
		amountInC, err := e.CalculateAmountDueInC(r.PaymentOptionsById)

		if err != nil {
			return 0, nil
		}

		if e.WasPaidToReserve {
			continue
		}

		totalInC += amountInC
	}

	return totalInC, nil
}
