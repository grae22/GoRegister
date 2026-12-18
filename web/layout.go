package web

import (
	"goregister/domain"
	"goregister/utils"
)

type Layout struct {
	HasTopBar         bool
	ShowAllEventsLink bool
	ShowJournalLink   bool
	CurrentUser       domain.User
}

func NewLayout(
	hasTopBar bool,
	ctx utils.RequestCtx,
) Layout {
	return Layout{
		HasTopBar:         hasTopBar,
		ShowAllEventsLink: ctx.User.HasPermission(domain.PermissionViewAllEvents),
		ShowJournalLink:   ctx.User.HasPermission(domain.PermissionViewJournal),
		CurrentUser:       ctx.User,
	}
}
