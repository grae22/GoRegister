package main

import (
	"context"
	"goregister/services"
	"goregister/web"
	"goregister/webapi"
	"log"
	"net/http"
	"os"
)

func main() {
	settingsService := services.NewSettingsService()

	googleSheetService, err := services.CreateGoogleSheetService(
		context.Background(),
		"18D1Hnp0L-FqjgnMaaR_SfXWrWn8aXnZsz9taaMv2Bh0")
	if err != nil {
		log.Fatalf("Failed to create google sheets service: %v", err)
		return
	}

	eventsService, err := services.NewEventsService(
		settingsService,
		googleSheetService)
	if err != nil {
		log.Fatalf("Failed to create events service: %v", err)
		return
	}

	usersService := services.NewUsersService()

	usersController, err := web.NewUsersController(usersService)
	if err != nil {
		log.Fatalf("Failed to create users controller: %v", err)
		return
	}

	userSessionApi, err := webapi.NewUserSessionApi(usersService)
	if err != nil {
		log.Fatalf("Failed to create user session api: %v", err)
		return
	}

	eventsController, err := web.NewEventsController(settingsService, eventsService, usersService)
	if err != nil {
		log.Fatalf("Failed to create events controller: %v", err)
		return
	}

	eventsApi, err := webapi.NewEventsApi(eventsService, usersService)
	if err != nil {
		log.Fatalf("Failed to create events api: %v", err)
		return
	}

	registersController, err := web.NewRegistersController(
		eventsService,
		settingsService,
		usersService)
	if err != nil {
		log.Fatalf("Failed to create registers controller: %v", err)
		return
	}

	registersApi, err := webapi.NewRegistersApi(
		eventsService,
		settingsService,
		usersService)
	if err != nil {
		log.Fatalf("Failed to create registers api: %v", err)
		return
	}

	paymentsService, err := services.NewPaymentsService()
	if err != nil {
		log.Fatalf("Failed to create payments service: %v", err)
		return
	}

	paymentsController, err := web.NewPaymentsController(
		paymentsService,
		usersService)
	if err != nil {
		log.Fatalf("Failed to create payments controller: %v", err)
		return
	}

	paymentsApi, err := webapi.NewPaymentsApi(
		paymentsService,
		usersService)
	if err != nil {
		log.Fatalf("Failed to create payments api: %v", err)
		return
	}

	journalController, err := web.NewJournalController(
		eventsService,
		paymentsService,
		usersService)
	if err != nil {
		log.Fatalf("Failed to create journal controller: %v", err)
		return
	}

	http.HandleFunc("/login", usersController.HandleLoginPage)
	http.HandleFunc("/api/usersession", userSessionApi.Handle)

	http.HandleFunc("/events/", eventsController.HandleEvents)
	http.HandleFunc("/addEvent", eventsController.HandleAddEvent)
	http.HandleFunc("/api/events", eventsApi.HandleEvents)

	http.HandleFunc("/registers/", registersController.HandleRegister)
	http.HandleFunc("/addRegisterEntry", registersController.HandleAddRegisterEntry)
	http.HandleFunc("/api/registers", registersApi.Handle)

	http.HandleFunc("/journal", journalController.HandleJournal)

	http.HandleFunc("/addPayment", paymentsController.HandlePayment)
	http.HandleFunc("/api/payments", paymentsApi.HandlePayment)

	http.ListenAndServe(":"+os.Getenv("PORT"), nil)
}
