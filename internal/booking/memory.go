package booking

// MemoryRooms is an in-memory RoomStore.
type MemoryRooms struct {
	rooms map[string]Room
}

func NewMemoryRooms() *MemoryRooms {
	return &MemoryRooms{rooms: make(map[string]Room)}
}

func (m *MemoryRooms) SaveRoom(r Room) error {
	m.rooms[r.ID] = r
	return nil
}

func (m *MemoryRooms) GetRoom(id string) (Room, error) {
	r, ok := m.rooms[id]
	if !ok {
		return Room{}, ErrNotFound
	}
	return r, nil
}

// MemoryReservations is an in-memory ReservationStore.
type MemoryReservations struct {
	byID   map[string]Reservation
	byRoom map[string][]string
}

func NewMemoryReservations() *MemoryReservations {
	return &MemoryReservations{
		byID:   make(map[string]Reservation),
		byRoom: make(map[string][]string),
	}
}

// Save creates or replaces a reservation. RoomID must not change on replace.
func (m *MemoryReservations) Save(r Reservation) error {
	if _, exists := m.byID[r.ID]; !exists {
		m.byRoom[r.RoomID] = append(m.byRoom[r.RoomID], r.ID)
	}
	m.byID[r.ID] = r
	return nil
}

func (m *MemoryReservations) Get(id string) (Reservation, error) {
	r, ok := m.byID[id]
	if !ok {
		return Reservation{}, ErrNotFound
	}
	return r, nil
}

// ListByRoom returns a copy, so callers cannot change the stored data.
func (m *MemoryReservations) ListByRoom(roomID string) ([]Reservation, error) {
	ids := m.byRoom[roomID]
	out := make([]Reservation, 0, len(ids))
	for _, id := range ids {
		out = append(out, m.byID[id])
	}
	return out, nil
}
