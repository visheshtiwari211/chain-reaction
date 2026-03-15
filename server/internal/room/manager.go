package room

import (
	"math/rand"
	"sync"
	"time"
)

const (
	codeLength     = 6
	cleanupInterval = 5 * time.Minute
	roomTimeout    = 5 * time.Minute
)

var codeChars = []byte("ABCDEFGHJKLMNPQRSTUVWXYZ23456789") // no I,O,0,1 to avoid confusion

// Manager handles room CRUD and cleanup.
type Manager struct {
	rooms map[string]*Room
	mu    sync.RWMutex
}

func NewManager() *Manager {
	m := &Manager{
		rooms: make(map[string]*Room),
	}
	go m.cleanupLoop()
	return m
}

func (m *Manager) CreateRoom(hostID, hostName string) *Room {
	m.mu.Lock()
	defer m.mu.Unlock()

	code := m.generateCode()
	room := NewRoom(code, hostID, hostName)
	m.rooms[code] = room
	return room
}

func (m *Manager) GetRoom(code string) *Room {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.rooms[code]
}

func (m *Manager) RemoveRoom(code string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.rooms, code)
}

func (m *Manager) generateCode() string {
	for {
		code := make([]byte, codeLength)
		for i := range code {
			code[i] = codeChars[rand.Intn(len(codeChars))]
		}
		s := string(code)
		if _, exists := m.rooms[s]; !exists {
			return s
		}
	}
}

func (m *Manager) cleanupLoop() {
	ticker := time.NewTicker(cleanupInterval)
	for range ticker.C {
		m.mu.Lock()
		now := time.Now()
		for code, room := range m.rooms {
			room.RLock()
			if now.Sub(room.LastActive) > roomTimeout {
				delete(m.rooms, code)
			}
			room.RUnlock()
		}
		m.mu.Unlock()
	}
}
