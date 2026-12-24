package services

import "goregister/domain"

type DataService interface {
	GetAllEvents() ([]*domain.EventRegister, bool)
	AddEvent(e *domain.EventRegister) bool
	UpdateEvent(e *domain.EventRegister) bool
}
