package web

import (
	"goregister/domain"
	"goregister/services"
	"goregister/utils"
	"html/template"
	"net/http"
	"time"
)

type JournalController struct {
	events   *services.EventsService
	payments *services.Payments
	users    *services.UsersService
}

type journalEntry struct {
	Date           time.Time
	Title          string
	Username       string
	ReceivedC      string
	PaidToReserveC string
	BalanceC       string
}

type journalPageData struct {
	Layout  Layout
	Users   []domain.User
	Entries []journalEntry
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
		Layout: NewLayout(true, *requestCtx),
		Users:  c.users.GetUsers(),
	}

	c.populateForDateRange(
		&data,
		time.Now().AddDate(0, -12, 0),
		time.Now())

	tmpl.ExecuteTemplate(w, "layout", data)
}

func (c *JournalController) populateForDateRange(
	pageData *journalPageData,
	start time.Time,
	end time.Time,
) {
	pageData.Entries = []journalEntry{}

	events := c.events.GetEventsForDateRange(start, end)

	// TODO: This needs to come from the service to be correct.
	balanceC := 0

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

		balanceC += amountC

		je := journalEntry{
			Date:      e.Date,
			Title:     e.Title,
			Username:  username,
			ReceivedC: utils.CentsToRandsStr(amountC),
			BalanceC:  utils.CentsToRandsStr(balanceC),
		}

		pageData.Entries = append(pageData.Entries, je)
	}
}
