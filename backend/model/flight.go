package model

import "time"

type Flight struct {
	ID                 int64     `db:"ID" json:"id"`
	DepartureTime      time.Time `db:"DepartureTime" json:"departureTime"`
	DestinationAirport string    `db:"DestinationAirport" json:"destinationAirport"`
	DepartureAirport   string    `db:"DepartureAirport" json:"departureAirport"`
	AvailableSeats     int       `db:"AvailableSeats" json:"availableSeats"`
}

type User struct {
	ID       int64  `db:"ID" json:"id"`
	Email    string `db:"Email" json:"email"`
	Username string `db:"Username" json:"username"`
	Password string `db:"Password" json:"-"`
}

type Purchase struct {
	ID             int64  `db:"ID" json:"id"`
	FlightID       int64  `db:"FlightID" json:"flightId"`
	CustomerName   string `db:"CustomerName" json:"customerName"`
	TouristNames   string `db:"TouristNames" json:"touristNames"`
	BillingAddress string `db:"BillingAddress" json:"billingAddress"`
	SeatsReserved  int    `db:"SeatsReserved" json:"seatsReserved"`
}
