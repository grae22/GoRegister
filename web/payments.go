package web

import (
	"goregister/domain"
	"goregister/services"
	"goregister/utils"
	"html/template"
	"net/http"

	"github.com/google/uuid"
)

type PaymentsController struct {
	payments *services.Payments
	users    *services.UsersService
}

type paymentPageData struct {
	Layout        Layout
	UserId        string
	Username      string
	IdempotencyId string
}

func NewPaymentsController(
	payments *services.Payments,
	users *services.UsersService,
) (*PaymentsController, error) {
	return &PaymentsController{
			payments: payments,
			users:    users,
		},
		nil
}

func (c *PaymentsController) HandlePayment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	requestCtx := utils.NewRequestContext(c.users, r)

	if !requestCtx.User.HasPermission(domain.PermissionMakePayment) {
		http.Redirect(
			w,
			r,
			"/login",
			http.StatusSeeOther)
		return

	}
	tmpl := template.Must(template.ParseFiles("html/layout.html", "html/payment.html"))

	data := paymentPageData{
		Layout:        NewLayout(true, *requestCtx),
		IdempotencyId: uuid.New().String(),
		UserId:        requestCtx.User.Id,
		Username:      requestCtx.User.Name,
	}

	tmpl.ExecuteTemplate(w, "layout", data)
}
