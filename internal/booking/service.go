package booking

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	ErrNotFound  = errors.New("booking: not found")
	ErrConflict  = errors.New("booking: slot conflict")
	ErrInvalid   = errors.New("booking: invalid argument")
	ErrCancelled = errors.New("booking: already cancelled")
)

type Room struct {
	ID   string
	Name string
}

type Reservation struct {
	ID        string
	RoomID    string
	Start     int // inclusive
	End       int // exclusive
	Cancelled bool
}

// RoomStore keeps rooms.
type RoomStore interface {
	SaveRoom(r Room) error
	GetRoom(id string) (Room, error) // ErrNotFound if missing
}

// ReservationStore keeps reservations.
type ReservationStore interface {
	Save(r Reservation) error                        // creates or replaces by ID
	Get(id string) (Reservation, error)              // ErrNotFound if missing
	ListByRoom(roomID string) ([]Reservation, error) // includes cancelled
}

// Service implements the booking rules on top of the stores.
type Service struct {
	rooms        RoomStore
	reservations ReservationStore
	nextID       int
}

func NewService(rooms RoomStore, res ReservationStore) *Service {
	return &Service{rooms: rooms, reservations: res}
}

// NewMemoryService returns a Service backed by in-memory stores.
func NewMemoryService() *Service {
	return NewService(NewMemoryRooms(), NewMemoryReservations())
}

func (s *Service) AddRoom(id, name string) error {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(name) == "" {
		return fmt.Errorf("add room: id and name must be non-empty: %w", ErrInvalid)
	}
	_, err := s.rooms.GetRoom(id)
	if err == nil {
		return fmt.Errorf("add room %q: duplicate id: %w", id, ErrInvalid)
	}
	if !errors.Is(err, ErrNotFound) {
		return fmt.Errorf("add room %q: get: %w", id, err)
	}
	if err := s.rooms.SaveRoom(Room{ID: id, Name: name}); err != nil {
		return fmt.Errorf("add room %q: save: %w", id, err)
	}
	return nil
}

func (s *Service) Book(roomID string, start, end int) (Reservation, error) {
	if _, err := s.rooms.GetRoom(roomID); err != nil {
		return Reservation{}, fmt.Errorf("book %s: get room: %w", roomID, err)
	}
	if start < 0 || start >= end || end > 24 {
		return Reservation{}, fmt.Errorf("book %s: slot [%d,%d): %w", roomID, start, end, ErrInvalid)
	}

	existing, err := s.reservations.ListByRoom(roomID)
	if err != nil {
		return Reservation{}, fmt.Errorf("book %s: list reservations: %w", roomID, err)
	}
	for _, r := range existing {
		if r.Cancelled {
			continue
		}
		if start < r.End && r.Start < end {
			return Reservation{}, fmt.Errorf("book %s: [%d,%d) overlaps %s: %w", roomID, start, end, r.ID, ErrConflict)
		}
	}

	res := Reservation{
		ID:     strconv.Itoa(s.nextID + 1),
		RoomID: roomID,
		Start:  start,
		End:    end,
	}
	if err := s.reservations.Save(res); err != nil {
		return Reservation{}, fmt.Errorf("book %s: save: %w", roomID, err)
	}
	s.nextID++
	return res, nil
}

func (s *Service) Cancel(reservationID string) error {
	res, err := s.reservations.Get(reservationID)
	if err != nil {
		return fmt.Errorf("cancel %s: get: %w", reservationID, err)
	}
	if res.Cancelled {
		return fmt.Errorf("cancel %s: %w", reservationID, ErrCancelled)
	}
	res.Cancelled = true
	if err := s.reservations.Save(res); err != nil {
		return fmt.Errorf("cancel %s: save: %w", reservationID, err)
	}
	return nil
}

func (s *Service) Get(reservationID string) (Reservation, error) {
	res, err := s.reservations.Get(reservationID)
	if err != nil {
		return Reservation{}, fmt.Errorf("get %s: %w", reservationID, err)
	}
	return res, nil
}

// ListRoom returns all reservations of a room, including cancelled ones.
func (s *Service) ListRoom(roomID string) ([]Reservation, error) {
	if _, err := s.rooms.GetRoom(roomID); err != nil {
		return nil, fmt.Errorf("list %s: get room: %w", roomID, err)
	}
	out, err := s.reservations.ListByRoom(roomID)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", roomID, err)
	}
	return out, nil
}
