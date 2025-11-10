package models

import "time"

type FlightLog struct {
	ID          int       `json:"id"`
	MissionID   int       `json:"mission_id"`
	PilotID     int       `json:"pilot_id"`
	DroneID     int       `json:"drone_id"`
	DurationHrs float64   `json:"duration_hours"`
	Notes       string    `json:"notes"`
	Date        time.Time `json:"date"`
}
