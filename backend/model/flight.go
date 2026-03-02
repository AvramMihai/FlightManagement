package model

import "time"

type Flight struct {
	ID                 int64
	DepartureTime      time.Time
	DestinationAirport string
	DepartureAirport   string
	Airport            string
	AvailableSeats     int
}

type User struct {
	ID       int64
	EMail    string
	Username string
	Password string
}

type Purchase struct {
	ID            int64
	FlightID      int64
	CustomerName  string
	TouristNames  string
	Address       string
	SeatsReserved int
}
