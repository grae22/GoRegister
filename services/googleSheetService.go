package services

import (
	"context"
	"encoding/json"
	"fmt"
	"goregister/domain"
	"log"
	"strings"
	"time"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

type GoogleSheetService struct {
	service       *sheets.Service
	spreadsheetId string
}

func CreateGoogleSheetService(
	ctx context.Context,
	spreadhsheetId string) (*GoogleSheetService, error) {

	svc, err := sheets.NewService(ctx, option.WithScopes(sheets.SpreadsheetsScope))
	if err != nil {
		log.Fatalf("Unable to retrieve Sheets client: %v", err)
		return nil, err
	}

	service := GoogleSheetService{
		service:       svc,
		spreadsheetId: spreadhsheetId,
	}

	return &service, nil
}

// EVENTS ---------------------------------------------------------------------

const (
	RegisterId = iota
	RegisterDate
	RegisterTitle
	RegisterOrganiserId
	RegisterEntriesAllowed
	RegisterPaymentOptions
)

func (s *GoogleSheetService) GetAllEvents() ([]*domain.EventRegister, bool) {
	events := []*domain.EventRegister{}

	resp, err := s.service.Spreadsheets.Values.Get(s.spreadsheetId, "Registers!A2:Z").Do()
	if err != nil {
		log.Printf("ERROR: Failed to retrieve events: %s", err)
		return events, false
	}

	for _, row := range resp.Values {
		date, err := time.Parse("2006-01-02", row[RegisterDate].(string))
		if err != nil {
			date = time.Date(2050, 1, 1, 0, 0, 0, 0, time.Now().Location())
		}

		paymentOptions := map[string]domain.PaymentOption{}
		err = json.Unmarshal([]byte(row[RegisterPaymentOptions].(string)), &paymentOptions)
		if err != nil {
			log.Printf("ERROR: Failed to unmarshal payment options: %s", err)
			return nil, false
		}

		registerId := row[RegisterId].(string)

		entries, ok := s.GetRegisterEntries(registerId)
		if !ok {
			log.Printf("ERROR: Failed to retrieve register entries.")
			return nil, false
		}

		e := domain.EventRegister{
			IdempotencyId:        registerId,
			Date:                 date,
			Title:                row[RegisterTitle].(string),
			OrganiserId:          row[RegisterOrganiserId].(string),
			AreNewEntriesAllowed: row[RegisterEntriesAllowed].(string) == "TRUE",
			PaymentOptionsById:   paymentOptions,
			Entries:              entries,
		}

		if strings.TrimSpace(e.IdempotencyId) == "" {
			continue
		}

		events = append(events, &e)
	}

	return events, true
}

func (s *GoogleSheetService) AddEvent(e *domain.EventRegister) bool {
	allEvents, ok := s.GetAllEvents()
	if !ok {
		log.Print("ERROR: Failed to retrieve all events.")
		return false
	}

	for _, e1 := range allEvents {
		if e.IdempotencyId == e1.IdempotencyId {
			log.Printf("Event already exists with id %s", e.IdempotencyId)
			return false
		}
	}

	paymentOptionsJson, err := json.Marshal(e.PaymentOptionsById)
	if err != nil {
		log.Printf("Failed to marshal payment options: %s", err)
		return false
	}

	row := &sheets.ValueRange{
		Values: [][]any{{
			e.IdempotencyId,
			e.Date.Format("2006-01-02"),
			e.Title,
			e.OrganiserId,
			e.AreNewEntriesAllowed,
			string(paymentOptionsJson),
		}},
	}

	_, err = s.service.Spreadsheets.Values.Append(
		s.spreadsheetId,
		"Registers",
		row).
		ValueInputOption("USER_ENTERED").
		InsertDataOption("INSERT_ROWS").
		Do()
	if err != nil {
		log.Printf("ERROR: Failed to append row: %s", err)
		return false
	}

	return true
}

func (s *GoogleSheetService) UpdateEvent(e *domain.EventRegister) bool {
	if e == nil {
		log.Print("ERROR: Cannot update nil event.")
		return false
	}

	log.Printf("Updating event with id %s...", e.IdempotencyId)

	allEvents, ok := s.GetAllEvents()
	if !ok {
		log.Print("ERROR: Failed to retrieve all events.")
		return false
	}

	idx := -1
	for i, e1 := range allEvents {
		if e1.IdempotencyId == e.IdempotencyId {
			idx = i + 2 // Sheet rows are 1 based & skip header.
			break
		}
	}

	if idx < 0 {
		log.Print("ERROR: Event not found.")
		return false
	}

	paymentOptionsStr, err := json.Marshal(e.PaymentOptionsById)
	if err != nil {
		log.Printf("ERROR: Failed to marshal payment options: %s", err)
		return false
	}

	values := sheets.ValueRange{Values: [][]any{{
		e.IdempotencyId,
		e.Date.Format("2006-01-02"),
		e.Title,
		e.OrganiserId,
		e.AreNewEntriesAllowed,
		string(paymentOptionsStr),
	}}}

	_, err = s.service.Spreadsheets.Values.Update(
		s.spreadsheetId,
		fmt.Sprintf("Registers!A%d", idx),
		&values).
		ValueInputOption("RAW").
		Do()
	if err != nil {
		log.Printf("ERROR: Update failed: %s", err)
		return false
	}

	return true
}

// REGISTER ENTRIES -----------------------------------------------------------

const (
	RegisterEntryId = iota
	RegisterEntryRegisterId
	RegisterEntryPersonName
	RegisterEntryContactNumber
	RegisterEntryRhinoCard
	RegisterEntryWasPaidToReserve
	RegisterEntryWasPermitIssued
	RegisterEntryConditionsAccepted
	RegisterEntryTimestamp
	RegisterEntryEntrantDetails
)

func (s *GoogleSheetService) GetRegisterEntries(registerId string) ([]*domain.EventRegisterEntry, bool) {
	log.Printf("Retrieving register entries for register %s", registerId)

	if strings.TrimSpace(registerId) == "" {
		log.Printf("ERROR: No register id provided.")
		return nil, false
	}

	entries := []*domain.EventRegisterEntry{}

	resp, err := s.service.Spreadsheets.Values.Get(s.spreadsheetId, "RegisterEntries!A2:Z").Do()
	if err != nil {
		log.Printf("ERROR: Failed to retrieve register entries: %s", err)
		return entries, false
	}

	for _, row := range resp.Values {
		timestamp, err := time.Parse("2006-01-02 15:04", row[RegisterEntryTimestamp].(string))
		if err != nil {
			timestamp = time.Date(1900, 1, 1, 0, 0, 0, 0, time.Now().Location())
		}

		entrantDetails := map[string]int{}
		err = json.Unmarshal([]byte(row[RegisterEntryEntrantDetails].(string)), &entrantDetails)
		if err != nil {
			log.Printf("ERROR: Failed to unmarshal entrant details: %s", err)
			return nil, false
		}

		if row[RegisterEntryRegisterId] != registerId {
			continue
		}

		e := domain.EventRegisterEntry{
			IdempotencyId:               row[RegisterEntryId].(string),
			PersonName:                  row[RegisterEntryPersonName].(string),
			PersonContactNumber:         row[RegisterEntryContactNumber].(string),
			RhinoCard:                   row[RegisterEntryRhinoCard].(string),
			EntrantCountByPaymentTypeId: entrantDetails,
			WasPaidToReserve:            row[RegisterEntryWasPaidToReserve].(string) == "TRUE",
			WasPermitIssued:             row[RegisterEntryWasPermitIssued].(string) == "TRUE",
			IsConditionsAccepted:        row[RegisterEntryConditionsAccepted].(string) == "TRUE",
			Timestamp:                   timestamp,
		}

		entries = append(entries, &e)
	}

	return entries, true
}

func (s *GoogleSheetService) AddRegisterEntry(
	registerId string,
	e *domain.EventRegisterEntry,
) bool {
	log.Printf("Retrieving register entries for register %s", registerId)

	entries, ok := s.GetRegisterEntries(registerId)
	if !ok {
		log.Print("ERROR: Failed to retrieve register entries.")
	}

	for _, e1 := range entries {
		if e.IdempotencyId == e1.IdempotencyId {
			log.Printf("Register entry already exists with id %s.", e.IdempotencyId)
			return false
		}
	}

	entrantDetailsStr, err := json.Marshal(e.EntrantCountByPaymentTypeId)
	if err != nil {
		log.Printf("ERROR: Failed to marshal entrant details: %s", err)
		return false
	}

	row := &sheets.ValueRange{
		Values: [][]any{{
			e.IdempotencyId,
			registerId,
			e.PersonName,
			e.PersonContactNumber,
			e.RhinoCard,
			e.WasPaidToReserve,
			e.WasPermitIssued,
			e.IsConditionsAccepted,
			e.Timestamp.Format("2006-01-02 15:04"),
			string(entrantDetailsStr),
		}},
	}

	_, err = s.service.Spreadsheets.Values.Append(
		s.spreadsheetId,
		"RegisterEntries",
		row).
		ValueInputOption("USER_ENTERED").
		InsertDataOption("INSERT_ROWS").
		Do()
	if err != nil {
		log.Printf("ERROR: Failed to append row: %s", err)
		return false
	}

	log.Print("Register entry added.")

	return true
}

// PAYMENTS -------------------------------------------------------------------

//gblast
