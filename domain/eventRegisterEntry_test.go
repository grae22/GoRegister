package domain

import (
	"testing"
	"time"
)

func TestNewEventRegisterEntry_WhenRequiredFieldBlank_ThenErrorReturned(t *testing.T) {
	// Arrange.
	const idempotencyId string = "123"
	const personName string = "name"
	const personContactNumber string = "+27123456789"
	const rhinoCard string = "G123"
	const isConditionsAccepted bool = true

	var entrantCountByType map[string]int = map[string]int{
		"cash": 0,
	}

	// Act.
	_, errIdempotency := NewEventRegisterEntry(
		"",
		personName,
		personContactNumber,
		rhinoCard,
		entrantCountByType,
		true,
		true,
		isConditionsAccepted,
		time.Now())

	_, errName := NewEventRegisterEntry(
		idempotencyId,
		" ",
		personContactNumber,
		rhinoCard,
		entrantCountByType,
		true,
		true,
		isConditionsAccepted,
		time.Now())

	_, errContact := NewEventRegisterEntry(
		idempotencyId,
		personName,
		" ",
		rhinoCard,
		entrantCountByType,
		true,
		true,
		isConditionsAccepted,
		time.Now())

	_, errEntrants := NewEventRegisterEntry(
		idempotencyId,
		personName,
		personContactNumber,
		rhinoCard,
		nil,
		true,
		true,
		isConditionsAccepted,
		time.Now())

	_, errConditions := NewEventRegisterEntry(
		idempotencyId,
		personName,
		personContactNumber,
		rhinoCard,
		entrantCountByType,
		true,
		true,
		false,
		time.Now())

	// Assert.
	if errIdempotency == nil {
		t.Error("No error returned when idempotency id invalid")
	}

	if errName == nil {
		t.Error("No error returned when person name invalid")
	}

	if errContact == nil {
		t.Error("No error returned when person contact invalid")
	}

	if errEntrants == nil {
		t.Error("No error returned on nil entrants object")
	}

	if errConditions != nil {
		t.Error("Error returned when conditions accepted false - this is allowed")
	}
}

func TestNewEventRegisterEntry_WhenParamsOk_ThenObjectReturned(t *testing.T) {
	// Arrange.
	const idempotencyId string = "123"
	const personName string = "name"
	const personContactNumber string = "+27123456789"
	const rhinoCard string = "G123"
	const isConditionsAccepted bool = true

	var entrantCountByType map[string]int = map[string]int{
		"cash": 0,
	}

	// Act.
	e, _ := NewEventRegisterEntry(
		idempotencyId,
		personName,
		personContactNumber,
		rhinoCard,
		entrantCountByType,
		true,
		true,
		isConditionsAccepted,
		time.Now())

	// Assert.
	if e == nil {
		t.Error("Nil entry returned")
	}
}
