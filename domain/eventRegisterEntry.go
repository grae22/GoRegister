package domain

import (
	"errors"
	"strings"
	"time"
)

type EventRegisterEntry struct {
	IdempotencyId               string
	PersonName                  string
	PersonContactNumber         string
	RhinoCard                   string
	EntrantCountByPaymentTypeId map[string]int
	WasPaidToReserve            bool
	WasPermitIssued             bool
	IsConditionsAccepted        bool
	Timestamp                   time.Time
}

func NewEventRegisterEntry(
	idempotencyId string,
	personName string,
	personContactNumber string,
	rhinoCard string,
	entrantCountByPaymentTypeId map[string]int,
	wasPaidToReserve bool,
	wasPermitIssued bool,
	isConditionsAccepted bool,
	timestamp time.Time,
) (*EventRegisterEntry, error) {

	personName = strings.TrimSpace(personName)
	personContactNumber = strings.TrimSpace(personContactNumber)

	if idempotencyId == "" {
		return nil, errors.New("Invalid idempotency id")
	}

	if personName == "" {
		return nil, errors.New("Invalid person name")
	}

	if personContactNumber == "" {
		return nil, errors.New("Invalid person contact number")
	}

	if len(entrantCountByPaymentTypeId) == 0 {
		return nil, errors.New("No entrant count data")
	}

	e := EventRegisterEntry{
		IdempotencyId:               idempotencyId,
		PersonName:                  personName,
		PersonContactNumber:         personContactNumber,
		RhinoCard:                   rhinoCard,
		EntrantCountByPaymentTypeId: entrantCountByPaymentTypeId,
		WasPaidToReserve:            wasPaidToReserve,
		WasPermitIssued:             wasPermitIssued,
		IsConditionsAccepted:        isConditionsAccepted,
		Timestamp:                   timestamp,
	}

	return &e, nil
}

func (e *EventRegisterEntry) CalculateAmountDueInC(paymentOptionsById map[string]PaymentOption) (int, error) {
	totalInC := 0

	for id, count := range e.EntrantCountByPaymentTypeId {
		opt, ok := paymentOptionsById[id]
		if !ok {
			return 0, errors.New("Invalid payment option id")
		}

		totalInC += opt.ValueInC * count
	}

	return totalInC, nil
}
