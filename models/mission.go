package models

import "time"

type MissionStatus string

const (
	MissionPlanned    MissionStatus = "planned"
	MissionInProgress MissionStatus = "in_progress"
	MissionCompleted  MissionStatus = "completed"
)

type Mission struct {
	ID              int           `json:"id"`
	Title           string        `json:"title"`
	Description     string        `json:"description"`
	Location        string        `json:"location"`
	ScheduledDate   time.Time     `json:"scheduled_date"`
	Status          MissionStatus `json:"status"`
	AssignedPilotID int           `json:"assigned_pilot_id"`
	AssignedDroneID int           `json:"assigned_drone_id"`
}
