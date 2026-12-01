package booking

import (
	"errors"
	"io"
	"testing"
)

// stubRooms is a RoomStore that fails on every call when fail is set.
type stubRooms struct {
	rooms map[string]Room
	fail  error
}

func (s *stubRooms) SaveRoom(r Room) error {
	if s.fail != nil {
		return s.fail
	}
	s.rooms[r.ID] = r
	return nil
}

func (s *stubRooms) GetRoom(id string) (Room, error) {
	if s.fail != nil {
		return Room{}, s.fail
	}
	r, ok := s.rooms[id]
	if !ok {
		return Room{}, ErrNotFound
	}
	return r, nil
}

// stubReservations is an empty ReservationStore with scripted errors.
type stubReservations struct {
	saveErr error
	listErr error
}

func (s *stubReservations) Save(Reservation) error { return s.saveErr }

func (s *stubReservations) Get(string) (Reservation, error) {
	return Reservation{}, ErrNotFound
}

func (s *stubReservations) ListByRoom(string) ([]Reservation, error) {
	return nil, s.listErr
}

func newMemoryWithRoom(t *testing.T) *Service {
	t.Helper()
	s := NewMemoryService()
	if err := s.AddRoom("orion", "Orion"); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestBookOverlap(t *testing.T) {
	tests := []struct {
		name       string
		start, end int
		wantErr    error
	}{
		{name: "same slot", start: 9, end: 11, wantErr: ErrConflict},
		{name: "overlaps end", start: 10, end: 12, wantErr: ErrConflict},
		{name: "overlaps start", start: 8, end: 10, wantErr: ErrConflict},
		{name: "inside", start: 9, end: 10, wantErr: ErrConflict},
		{name: "covers", start: 8, end: 12, wantErr: ErrConflict},
		{name: "adjacent after", start: 11, end: 12},
		{name: "adjacent before", start: 8, end: 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newMemoryWithRoom(t)
			if _, err := s.Book("orion", 9, 11); err != nil {
				t.Fatal(err)
			}
			_, err := s.Book("orion", tt.start, tt.end)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestBookAfterCancel(t *testing.T) {
	s := newMemoryWithRoom(t)
	first, err := s.Book("orion", 9, 11)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Cancel(first.ID); err != nil {
		t.Fatal(err)
	}
	second, err := s.Book("orion", 9, 11)
	if err != nil {
		t.Fatalf("rebook: %v", err)
	}
	if second.ID == first.ID {
		t.Fatalf("id reused: %s", second.ID)
	}
	if err := s.Cancel(first.ID); !errors.Is(err, ErrCancelled) {
		t.Fatalf("second cancel: got %v, want %v", err, ErrCancelled)
	}
}

func TestStoreErrorsBubble(t *testing.T) {
	room := map[string]Room{"orion": {ID: "orion", Name: "Orion"}}

	tests := []struct {
		name  string
		rooms *stubRooms
		res   *stubReservations
	}{
		{
			name:  "room store fails on get",
			rooms: &stubRooms{fail: io.ErrClosedPipe},
			res:   &stubReservations{},
		},
		{
			name:  "reservation list fails",
			rooms: &stubRooms{rooms: room},
			res:   &stubReservations{listErr: io.ErrClosedPipe},
		},
		{
			name:  "reservation save fails",
			rooms: &stubRooms{rooms: room},
			res:   &stubReservations{saveErr: io.ErrClosedPipe},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewService(tt.rooms, tt.res)
			_, err := s.Book("orion", 9, 11)
			if !errors.Is(err, io.ErrClosedPipe) {
				t.Fatalf("got %v, want %v", err, io.ErrClosedPipe)
			}
		})
	}
}

func TestCancelMissing(t *testing.T) {
	s := NewMemoryService()
	if err := s.Cancel("404"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v, want %v", err, ErrNotFound)
	}
}
