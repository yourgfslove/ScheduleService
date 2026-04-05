package model

import "time"

// ShowerSlot describes a single booked slot for a shower day.
type ShowerSlot struct {
	From   int32  `json:"from"`
	Till   int32  `json:"till"`
	Gender string `json:"gender"`
}

// ShowerSchedule — 7 days of the week, each day is an array of slots.
type ShowerSchedule [7][]ShowerSlot

type Shower struct {
	ID          string
	DormitoryID string
	Location    string
	Schedule    ShowerSchedule
	CreatedAt   time.Time
}

type WashingMachine struct {
	ID          string
	DormitoryID string
	Location    string
	CreatedAt   time.Time
	Bookings    []Booking
}

type Booking struct {
	ID               string
	WashingMachineID string
	UserID           string
	BookingDate      time.Time
	FromMinutes      int32
	TillMinutes      int32
	CreatedAt        time.Time
}
