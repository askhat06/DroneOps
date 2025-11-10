package models

import "time"

type DroneStatus string

const (
	StatusActive      DroneStatus = "active"
	StatusMaintenance DroneStatus = "maintenance"
	StatusRetired     DroneStatus = "retired"
)

type Drone struct {
	ID              int         `json:"id"`
	Name            string      `json:"name"`
	SerialNumber    string      `json:"serial_number"`
	Status          DroneStatus `json:"status"`
	TotalFlightHrs  float64     `json:"total_flight_hours"`
	LastServiceDate time.Time   `json:"last_service_date"`
}
