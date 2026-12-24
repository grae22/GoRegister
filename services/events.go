package services

import (
	"errors"
	"goregister/domain"
	"goregister/dto"
	"log"
	"time"
)

type EventsService struct {
	settings *SettingsService
	data     DataService
}

func NewEventsService(
	settings *SettingsService,
	data DataService,
) (*EventsService, error) {
	if settings == nil {
		return nil, errors.New("Nil settings service")
	}

	if data == nil {
		return nil, errors.New("Nil data service")
	}
	/*
		date1, _ := time.Parse("2006-01-02", "2026-10-11")
		date2, _ := time.Parse("2006-01-02", "2026-11-13")

		r1, _ := domain.NewEventRegister(
			uuid.New().String(),
			date1,
			"The Gutter",
			"neilw",
			settings.GetPaymentOptions())

		r2, _ := domain.NewEventRegister(
			uuid.New().String(),
			date2,
			"Rumdoodle",
			"graemeb",
			settings.GetPaymentOptions())

		e, _ := domain.NewEventRegisterEntry(
			uuid.NewString(),
			"Brad Inggs",
			"+27824659740",
			"",
			map[string]int{
				"adult": 1,
			},
			false,
			false,
			true,
			date1)
		r2.AddEntry(e)

		e, _ = domain.NewEventRegisterEntry(
			uuid.NewString(),
			"Warwick Hastie",
			"+27761983282",
			"G567241",
			map[string]int{
				"rhino": 1,
			},
			false,
			false,
			true,
			date1)
		r2.AddEntry(e)

		e, _ = domain.NewEventRegisterEntry(
			uuid.NewString(),
			"Rory Nielson",
			"+27827874152",
			"",
			map[string]int{
				"adult": 2,
				"child": 1,
			},
			false,
			false,
			true,
			date1)
		r2.AddEntry(e)

		e, _ = domain.NewEventRegisterEntry(
			uuid.NewString(),
			"Graeme Bruschi",
			"+27723955929",
			"G556769",
			map[string]int{
				"rhino": 1,
			},
			false,
			false,
			true,
			date1)
		r2.AddEntry(e)

		e, _ = domain.NewEventRegisterEntry(
			uuid.NewString(),
			"Donovan",
			"+27721234567",
			"",
			map[string]int{
				"adult": 2,
			},
			true,
			false,
			true,
			date1)
		r2.AddEntry(e)
	*/

	return &EventsService{
			settings: settings,
			data:     data,
		},
		nil
}

func (s *EventsService) GetEvents() []*domain.EventRegister {
	events, ok := s.data.GetAllEvents()
	if !ok {
		log.Print("ERROR: Failed to retrieve all events.")
		return []*domain.EventRegister{}
	}
	return events
}

func (s *EventsService) GetEventsForDateRange(
	start time.Time,
	end time.Time,
) []*domain.EventRegister {
	events := []*domain.EventRegister{}

	allEvents, ok := s.data.GetAllEvents()
	if !ok {
		log.Print("ERROR: Failed to retrieve all events.")
		return []*domain.EventRegister{}
	}

	for _, e := range allEvents {
		if e.Date.Before(start) || e.Date.After(end) {
			continue
		}

		events = append(events, e)
	}

	return events
}

func (s *EventsService) GetEvent(id string) *domain.EventRegister {
	allEvents, ok := s.data.GetAllEvents()
	if !ok {
		log.Print("ERROR: Failed to retrieve all events.")
		return nil
	}

	for _, e := range allEvents {
		if e.IdempotencyId == id {
			return e
		}
	}

	return nil
}

func (s *EventsService) AddEvent(newEvent dto.AddEvent) bool {
	e, err := domain.NewEventRegister(
		newEvent.IdempotencyId,
		newEvent.Date,
		newEvent.Title,
		newEvent.OrganiserId,
		s.settings.GetPaymentOptions())

	if err != nil {
		return false
	}

	if !s.data.AddEvent(e) {
		log.Print("ERROR: Failed to add event.")
		return false
	}

	return true
}

func (s *EventsService) UpdateEvent(newEvent *dto.AddEvent) bool {
	e := s.GetEvent(newEvent.IdempotencyId)
	if e == nil {
		return false
	}

	e.Date = newEvent.Date
	e.Title = newEvent.Title
	e.OrganiserId = newEvent.OrganiserId

	if e.AreNewEntriesAllowed != newEvent.AreNewEntriesAllowed {
		if newEvent.AreNewEntriesAllowed {
			e.UnblockEntries()
		} else {
			e.BlockEntries()
		}
	}

	return s.data.UpdateEvent(e)
}

func (s *EventsService) AddRegisterEntry(newEntry dto.AddRegisterEntry) error {
	e := s.GetEvent(newEntry.EventId)
	if e == nil {
		return errors.New("Event not found")
	}

	for _, entry := range e.Entries {
		if entry.IdempotencyId == newEntry.IdempotencyId {
			return nil
		}
	}

	ne, err := domain.NewEventRegisterEntry(
		newEntry.IdempotencyId,
		newEntry.Name,
		newEntry.ContactNumber,
		newEntry.RhinoCard,
		newEntry.EntrantCountByPaymentType,
		newEntry.WasPaidToReserve,
		newEntry.WasPermitIssued,
		newEntry.IsConditionsAccepted,
		time.Now())

	if err != nil {
		return err
	}

	ok := s.data.AddRegisterEntry(
		newEntry.EventId,
		ne)
	if !ok {
		return errors.New("DAL failed to add register entry")
	}

	return nil
}
