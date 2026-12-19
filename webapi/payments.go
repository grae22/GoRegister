package webapi

import (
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

	date, err := time.Parse("2006-01-02", r.FormValue("date"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	amountC, err := strconv.Atoi(r.FormValue("amount"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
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
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	http.Redirect(
		w,
		r,
		"/journal",
		http.StatusSeeOther)
}
