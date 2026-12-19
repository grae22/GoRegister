package webapi

import (
	"fmt"
	"goregister/dto"
	"goregister/services"
	"net/http"
	"strconv"
	"time"
)

type Payments struct {
	payments *services.Payments
	users    *services.UsersService
}

func NewPaymentsApi(
	payments *services.Payments,
	users *services.UsersService,

) (*Payments, error) {
	return &Payments{
			payments: payments,
			users:    users,
		},
		nil
}

func (a *Payments) HandlePayment(w http.ResponseWriter, r *http.Request) {
	userId := r.FormValue("userId")

	_, ok := a.users.GetUserById(userId)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	dateStr := r.FormValue("date")
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		fmt.Fprintf(w, "ERROR: Invalid date provided: \"%s\" (%s)", dateStr, err)
		return
	}

	amountStr := r.FormValue("amount")
	amountC, err := strconv.Atoi(amountStr)
	if err != nil {
		fmt.Fprintf(w, "ERROR: Invalid amount provided: \"%s\" (%s)", amountStr, err)
		return
	}
	amountC *= 100

	err = a.payments.NewPayment(
		dto.Payment{
			IdempotencyId: r.FormValue("idempotencyId"),
			UserId:        userId,
			Date:          date,
			Reference:     r.FormValue("reference"),
			AmountInC:     amountC,
		})

	if err != nil {
		fmt.Fprintf(w, "ERROR: Failed to add payment: %s", err)
		return
	}

	http.Redirect(
		w,
		r,
		"/journal",
		http.StatusSeeOther)
}
