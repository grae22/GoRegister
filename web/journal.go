package web

import (
	"fmt"
	"goregister/domain"
	"goregister/services"
	"goregister/utils"
	"html/template"
	"net/http"
	"slices"
	"time"
)

type JournalController struct {
	events   *services.EventsService
	payments *services.Payments
	users    *services.UsersService
}

type journalEntry struct {
	Id             string
	Date           time.Time
	Title          string
	Username       string
	ReceivedC      string
	PaidToReserveC string
	BalanceC       string
}

type journalPageData struct {
	Layout          Layout
	Users           []domain.User
	Entries         []*journalEntry
	ShowPaymentLink bool
}

func NewJournalController(
	events *services.EventsService,
	payments *services.Payments,
	users *services.UsersService,
) (*JournalController, error) {
	return &JournalController{
			events:   events,
			payments: payments,
			users:    users,
		},
		nil
}

func (c *JournalController) HandleJournal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	requestCtx := utils.NewRequestContext(c.users, r)

	if !requestCtx.User.HasPermission(domain.PermissionViewJournal) {
		http.Redirect(
			w,
			r,
			"/login",
			http.StatusSeeOther)
		return
	}

	tmpl := template.
		Must(template.New("journal").
			Funcs(template.FuncMap{"centsToRandsStr": utils.CentsToRandsStr}).
			ParseFiles("html/layout.html", "html/journal.html"))

	data := journalPageData{
		Layout:          NewLayout(true, *requestCtx),
		Users:           c.users.GetUsers(),
		ShowPaymentLink: requestCtx.User.HasPermission(domain.PermissionMakePayment),
	}

	c.populateForDateRange(
		&data,
		time.Now().AddDate(0, -6, 0),
		time.Now())

	tmpl.ExecuteTemplate(w, "layout", data)
}

func (c *JournalController) populateForDateRange(
	pageData *journalPageData,
	start time.Time,
	end time.Time,
) {
	pageData.Entries = []*journalEntry{}
	amountById := map[string]int{}

	// Events.
	events := c.events.GetEventsForDateRange(start, end)

	for _, e := range events {
		var username string
		if user, ok := c.users.GetUserById(e.OrganiserId); !ok {
			username = "UNKNOWN"
		} else {
			username = user.Name
		}

		amountC, err := e.CalculateAmountDueInC()
		if err != nil {
			// TODO: Better way to signal error?
			amountC = -9999
		}

		je := journalEntry{
			Id:             e.IdempotencyId,
			Date:           e.Date,
			Title:          e.Title,
			Username:       username,
			ReceivedC:      utils.CentsToRandsStr(amountC),
			PaidToReserveC: "-",
		}

		pageData.Entries = append(pageData.Entries, &je)

		amountById[je.Id] = amountC
	}

	// Payments.
	payments, err := c.payments.GetPayments(start, end)
	if err != nil {
		// TODO: error handling.
		return
	}

	for _, p := range payments {
		var username string
		if user, ok := c.users.GetUserById(p.UserId); !ok {
			username = "UNKNOWN"
		} else {
			username = user.Name
		}

		je := journalEntry{
			Id:             p.IdempotencyId,
			Date:           p.Date,
			Title:          fmt.Sprintf("(Payment to KKNR) Ref: %s", p.Reference),
			Username:       username,
			ReceivedC:      "-",
			PaidToReserveC: utils.CentsToRandsStr(p.AmountInC),
		}

		pageData.Entries = append(pageData.Entries, &je)

		amountById[je.Id] = -p.AmountInC
	}

	// Sort by date.
	slices.SortFunc(
		pageData.Entries,
		func(a *journalEntry, b *journalEntry) int {
			return a.Date.Compare(b.Date)
		})

	// TODO: This needs to come from the service to be correct opening balance.
	//       Potentially store the closing balance (calc'd on payment) & work backwards.
	balanceC := 0

	for _, e := range pageData.Entries {
		balanceC += amountById[e.Id]
		e.BalanceC = utils.CentsToRandsStr(balanceC)
	}
}
