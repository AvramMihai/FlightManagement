package main

import (
	"flight-management/handler"
	"flight-management/model"
	"flight-management/repository/sqlite"
	"flight-management/service"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/jmoiron/sqlx"
	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

type Config struct {
	DbPath  string
	LogFile string
	Port    string
}

func initDB(db *sqlx.DB) {
	schema := `
	CREATE TABLE IF NOT EXISTS Flights (
		ID INTEGER PRIMARY KEY AUTOINCREMENT,
		DepartureTime DATETIME NOT NULL,
		DestinationAirport TEXT NOT NULL,
		DepartureAirport TEXT NOT NULL,
		AvailableSeats INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS Users (
		ID INTEGER PRIMARY KEY AUTOINCREMENT,
		Email TEXT NOT NULL,
		Username TEXT NOT NULL UNIQUE,
		Password TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS Purchases (
		ID INTEGER PRIMARY KEY AUTOINCREMENT,
		FlightID INTEGER NOT NULL,
		CustomerName TEXT NOT NULL,
		TouristNames TEXT NOT NULL,
		BillingAddress TEXT NOT NULL,
		SeatsReserved INTEGER NOT NULL DEFAULT 0,
		FOREIGN KEY (FlightID) REFERENCES Flights(ID)
	);
	`
	db.MustExec(schema)
}

func seedData(db *sqlx.DB, logger *slog.Logger) {
	var count int
	err := db.Get(&count, "SELECT COUNT(*) FROM Flights")
	if err != nil || count > 0 {
		return // already seeded or error
	}

	logger.Info("Seeding sample data...")

	flights := []model.Flight{
		{DepartureTime: time.Now().Add(24 * time.Hour), DepartureAirport: "OTP", DestinationAirport: "LHR", AvailableSeats: 150},
		{DepartureTime: time.Now().Add(48 * time.Hour), DepartureAirport: "OTP", DestinationAirport: "CDG", AvailableSeats: 120},
		{DepartureTime: time.Now().Add(72 * time.Hour), DepartureAirport: "OTP", DestinationAirport: "FCO", AvailableSeats: 90},
		{DepartureTime: time.Now().Add(24 * time.Hour), DepartureAirport: "OTP", DestinationAirport: "BCN", AvailableSeats: 200},
		{DepartureTime: time.Now().Add(48 * time.Hour), DepartureAirport: "CLJ", DestinationAirport: "LHR", AvailableSeats: 80},
		{DepartureTime: time.Now().Add(96 * time.Hour), DepartureAirport: "CLJ", DestinationAirport: "MUC", AvailableSeats: 60},
	}

	for _, f := range flights {
		_, err := db.NamedExec(
			"INSERT INTO Flights (DepartureTime, DestinationAirport, DepartureAirport, AvailableSeats) VALUES (:DepartureTime, :DestinationAirport, :DepartureAirport, :AvailableSeats)",
			f,
		)
		if err != nil {
			logger.Error("Failed to seed flight", "err", err)
		}
	}

	logger.Info("Seeded sample data", "flights", len(flights))
}

func main() {
	var conf Config
	_, err := toml.DecodeFile("config.toml", &conf)
	if err != nil {
		log.Fatal(err)
	}

	if conf.Port == "" {
		conf.Port = "8080"
	}

	db, err := sqlx.Open("sqlite3", conf.DbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	logFile, err := os.OpenFile(conf.LogFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	logger := slog.New(slog.NewTextHandler(logFile, &slog.HandlerOptions{Level: slog.LevelInfo}))

	// Initialize DB schema and seed data
	initDB(db)
	seedData(db, logger)

	// Repositories
	flightRepo := sqlite.NewFlightRepository(db, logger)
	purchaseRepo := sqlite.NewPurchaseRepository(db, logger)

	// Services
	flightService := service.NewFlightService(flightRepo, purchaseRepo, logger)
	purchaseService := service.NewPurchaseService(purchaseRepo, flightRepo, logger)

	// Handlers
	flightHandler := handler.NewFlightHandler(flightService, logger)
	purchaseHandler := handler.NewPurchaseHandler(purchaseService, logger)

	// Routes
	mux := http.NewServeMux()
	flightHandler.RegisterRoutes(mux)
	purchaseHandler.RegisterRoutes(mux)

	// Apply middleware
	wrapped := handler.CORS(handler.JSON(mux))

	addr := fmt.Sprintf(":%s", conf.Port)
	fmt.Printf("Server starting on http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, wrapped); err != nil {
		log.Fatal(err)
	}
}
