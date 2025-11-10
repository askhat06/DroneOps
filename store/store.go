package store

import (
	"drone-ops/models"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var ErrUserExists = errors.New("user already exists")

type Store struct {
	mu                     sync.RWMutex
	users                  map[string]models.User
	drones                 map[int]models.Drone
	missions               map[int]models.Mission
	flightlogs             map[int]models.FlightLog
	seqU, seqD, seqM, seqF int
}

func NewStore() *Store {
	s := &Store{
		users:      make(map[string]models.User),
		drones:     make(map[int]models.Drone),
		missions:   make(map[int]models.Mission),
		flightlogs: make(map[int]models.FlightLog),
	}
	s.seedUsers()
	s.seedDrones()
	s.seedMissions()
	s.seedFlightLogs()
	return s
}

// Users

func hashPassword(pw string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(h), nil
}

func (s *Store) seedUsers() {
	if _, err := s.CreateUser("admin@ops.kz", "admin123", models.RoleAdmin, "System Admin"); err != nil {
		panic(err)
	}
	if _, err := s.CreateUser("dispatch@ops.kz", "dispatch123", models.RoleDispatcher, "Dispatcher"); err != nil {
		panic(err)
	}
	if _, err := s.CreateUser("pilot@ops.kz", "pilot123", models.RolePilot, "Pilot #1"); err != nil {
		panic(err)
	}
}

func (s *Store) CreateUser(email, pw string, role models.Role, name string) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[email]; exists {
		return models.User{}, ErrUserExists
	}

	hashedPW, err := hashPassword(pw)
	if err != nil {
		return models.User{}, err
	}

	s.seqU++
	u := models.User{
		ID:       s.seqU,
		Email:    email,
		Password: hashedPW,
		FullName: name,
		Role:     role,
	}
	s.users[email] = u
	return u, nil
}

func (s *Store) GetUser(email string) (models.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[email]
	return u, ok
}

func (s *Store) ListUsers() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []models.User{}
	for _, u := range s.users {
		out = append(out, u)
	}
	return out
}

func (s *Store) DeleteUser(email string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[email]; !ok {
		return false
	}
	delete(s.users, email)
	return true
}

// Drones

func (s *Store) seedDrones() {
	s.CreateDrone(models.Drone{
		Name:            "DJI Mavic 3",
		SerialNumber:    "SN001",
		Status:          models.StatusActive,
		TotalFlightHrs:  128.4,
		LastServiceDate: time.Now().AddDate(0, -1, 0),
	})
	s.CreateDrone(models.Drone{
		Name:            "Matrice 30T",
		SerialNumber:    "SN002",
		Status:          models.StatusMaintenance,
		TotalFlightHrs:  542.1,
		LastServiceDate: time.Now().AddDate(0, -2, 0),
	})
}

func (s *Store) ListDrones() []models.Drone {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []models.Drone{}
	for _, d := range s.drones {
		out = append(out, d)
	}
	return out
}

func (s *Store) CreateDrone(d models.Drone) models.Drone {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seqD++
	d.ID = s.seqD
	if d.LastServiceDate.IsZero() {
		d.LastServiceDate = time.Now()
	}
	s.drones[d.ID] = d
	return d
}

func (s *Store) UpdateDrone(id int, new models.Drone) (models.Drone, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.drones[id]; !ok {
		return models.Drone{}, false
	}
	new.ID = id
	s.drones[id] = new
	return new, true
}

func (s *Store) DeleteDrone(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.drones[id]; !ok {
		return false
	}
	delete(s.drones, id)
	return true
}

//Missions

func (s *Store) seedMissions() {
	s.CreateMission(models.Mission{
		Title:           "Test Mapping — City Park",
		Description:     "Survey of Oskemen central area",
		Location:        "49.97N, 82.60E",
		Status:          models.MissionPlanned,
		AssignedPilotID: 3,
		AssignedDroneID: 1,
		ScheduledDate:   time.Now().AddDate(0, 0, 7),
	})
}

func (s *Store) ListMissions() []models.Mission {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []models.Mission{}
	for _, m := range s.missions {
		out = append(out, m)
	}
	return out
}

func (s *Store) CreateMission(m models.Mission) models.Mission {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seqM++
	m.ID = s.seqM
	if m.ScheduledDate.IsZero() {
		m.ScheduledDate = time.Now()
	}

	s.missions[m.ID] = m
	return m
}

func (s *Store) UpdateMission(id int, new models.Mission) (models.Mission, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.missions[id]; !ok {
		return models.Mission{}, false
	}
	new.ID = id
	s.missions[id] = new
	return new, true
}

func (s *Store) DeleteMission(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.missions[id]; !ok {
		return false
	}
	delete(s.missions, id)
	return true
}

//Flight Logs

func (s *Store) seedFlightLogs() {
	s.CreateFlightLog(models.FlightLog{
		MissionID:   1,
		PilotID:     3,
		DroneID:     1,
		DurationHrs: 1.6,
		Notes:       "Routine mission, minor wind gusts",
		Date:        time.Now().AddDate(0, 0, -3),
	})
}

func (s *Store) ListFlightLogs(filter map[string]string) []models.FlightLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []models.FlightLog{}

	for _, f := range s.flightlogs {
		match := true

		if pid, ok := filter["pilot_id"]; ok && pid != "" {
			if strconv.Itoa(f.PilotID) != pid {
				match = false
			}
		}
		if mid, ok := filter["mission_id"]; ok && mid != "" {
			if strconv.Itoa(f.MissionID) != mid {
				match = false
			}
		}
		if from, ok := filter["from"]; ok && from != "" {
			if tFrom, err := time.Parse("2006-01-02", from); err == nil {
				if f.Date.Before(tFrom) {
					match = false
				}
			} else {
				match = false
			}
		}
		if to, ok := filter["to"]; ok && to != "" {
			if tTo, err := time.Parse("2006-01-02", to); err == nil {
				if f.Date.After(tTo) {
					match = false
				}
			} else {
				match = false
			}
		}

		if match {
			out = append(out, f)
		}
	}
	return out
}

func (s *Store) CreateFlightLog(f models.FlightLog) models.FlightLog {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seqF++
	f.ID = s.seqF
	if f.Date.IsZero() {
		f.Date = time.Now()
	}
	s.flightlogs[f.ID] = f
	return f
}

func (s *Store) UpdateFlightLog(id int, new models.FlightLog) (models.FlightLog, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.flightlogs[id]; !ok {
		return models.FlightLog{}, false
	}
	new.ID = id
	s.flightlogs[id] = new
	return new, true
}

func (s *Store) DeleteFlightLog(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.flightlogs[id]; !ok {
		return false
	}
	delete(s.flightlogs, id)
	return true
}
