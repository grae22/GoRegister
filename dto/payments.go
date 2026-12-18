package dto

import "time"

type Payment struct {
	IdempotencyId string
	UserId        string
	Date          time.Time
	AmountInC     int
	Reference     string
}
