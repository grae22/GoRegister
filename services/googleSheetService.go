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

const (
	EventId = iota
	EventDate
	EventTitle
	EventOrganiserId
	EventEntriesAllowed
	EventPaymentOptions
)

type GoogleSheetService struct {
	service       *sheets.Service
	spreadsheetId string
}

func CreateGoogleSheetService(
	ctx context.Context,
	spreadhsheetId string) (*GoogleSheetService, error) {

	svc, err := sheets.NewService(ctx, option.WithCredentialsFile("key.json"))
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

func (s *GoogleSheetService) GetAllEvents() ([]*domain.EventRegister, bool) {
	events := []*domain.EventRegister{}

	resp, err := s.service.Spreadsheets.Values.Get(s.spreadsheetId, "Events!A2:Z").Do()
	if err != nil {
		log.Printf("ERROR: Failed to retrieve events: %s", err)
		return events, false
	}

	for _, row := range resp.Values {
		date, err := time.Parse("2006-01-02", row[EventDate].(string))
		if err != nil {
			date = time.Date(2050, 1, 1, 0, 0, 0, 0, nil)
		}

		paymentOptions := map[string]domain.PaymentOption{}
		err = json.Unmarshal([]byte(row[EventPaymentOptions].(string)), &paymentOptions)
		if err != nil {
			log.Printf("ERROR: Failed to unmarshal payment options: %s", err)
			return nil, false
		}

		e := domain.EventRegister{
			IdempotencyId:        row[EventId].(string),
			Date:                 date,
			Title:                row[EventTitle].(string),
			OrganiserId:          row[EventOrganiserId].(string),
			AreNewEntriesAllowed: row[EventEntriesAllowed].(string) == "TRUE",
			PaymentOptionsById:   paymentOptions,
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
		"Events",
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
		fmt.Sprintf("Events!A%d", idx),
		&values).
		ValueInputOption("RAW").
		Do()
	if err != nil {
		log.Printf("ERROR: Update failed: %s", err)
		return false
	}

	return true
}

func indexToColLetter(idx int) string {
	s := ""
	for idx >= 0 {
		s = string(rune('A'+idx%26)) + s
		idx = idx/26 - 1
	}
	return s
}
