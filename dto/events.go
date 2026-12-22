package dto

import "time"

type AddEvent struct {
	IdempotencyId        string
	Date                 time.Time
	Title                string
	OrganiserId          string
	AreNewEntriesAllowed bool
}

type AddRegisterEntry struct {
	IdempotencyId             string
	EventId                   string
	Name                      string
	ContactNumber             string
	RhinoCard                 string
	EntrantCountByPaymentType map[string]int
	WasPaidToReserve          bool
	WasPermitIssued           bool
	IsConditionsAccepted      bool
}
