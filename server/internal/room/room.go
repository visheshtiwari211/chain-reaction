package room

import (
	"sync"
	"time"

	"github.com/visheshtiwari/chain_reaction/server/internal/game"
)

type Phase string

const (
	PhaseWaiting  Phase = "waiting"
	PhasePlaying  Phase = "playing"
	PhaseFinished Phase = "finished"
)

const (
	MaxPlayers = 4
	BoardRows  = 9
	BoardCols  = 6
)

// PlayerInfo holds info about a player in a room (human or AI).
type PlayerInfo struct {
	ClientID string `json:"client_id"`
	Name     string `json:"name"`
	PlayerID int    `json:"player_id"`
	IsAI     bool   `json:"is_ai"`
	AIType   string `json:"ai_type,omitempty"`
}

// Room represents a game room.
type Room struct {
	Code       string       `json:"code"`
	HostID     string       `json:"host_id"`
	Players    []PlayerInfo `json:"players"`
	Phase      Phase        `json:"phase"`
	GameState  *game.GameState `json:"-"`
	LastActive time.Time    `json:"-"`
	mu         sync.RWMutex
}

func NewRoom(code, hostID, hostName string) *Room {
	return &Room{
		Code:   code,
		HostID: hostID,
		Players: []PlayerInfo{
			{ClientID: hostID, Name: hostName, PlayerID: 0},
		},
		Phase:      PhaseWaiting,
		LastActive: time.Now(),
	}
}

func (r *Room) Lock()    { r.mu.Lock() }
func (r *Room) Unlock()  { r.mu.Unlock() }
func (r *Room) RLock()   { r.mu.RLock() }
func (r *Room) RUnlock() { r.mu.RUnlock() }

func (r *Room) AddPlayer(clientID, name string) (int, bool) {
	if len(r.Players) >= MaxPlayers {
		return -1, false
	}
	if r.Phase != PhaseWaiting {
		return -1, false
	}
	playerID := len(r.Players)
	r.Players = append(r.Players, PlayerInfo{
		ClientID: clientID,
		Name:     name,
		PlayerID: playerID,
	})
	r.LastActive = time.Now()
	return playerID, true
}

func (r *Room) AddAI(aiType string) (int, bool) {
	if len(r.Players) >= MaxPlayers {
		return -1, false
	}
	if r.Phase != PhaseWaiting {
		return -1, false
	}
	playerID := len(r.Players)
	name := "AI"
	switch aiType {
	case "greedy":
		name = "AI (Greedy)"
	case "minimax":
		name = "AI (Minimax)"
	default:
		aiType = "greedy"
		name = "AI (Greedy)"
	}
	r.Players = append(r.Players, PlayerInfo{
		ClientID: "",
		Name:     name,
		PlayerID: playerID,
		IsAI:     true,
		AIType:   aiType,
	})
	r.LastActive = time.Now()
	return playerID, true
}

func (r *Room) RemovePlayer(clientID string) {
	for i, p := range r.Players {
		if p.ClientID == clientID {
			r.Players = append(r.Players[:i], r.Players[i+1:]...)
			// Re-assign player IDs
			for j := i; j < len(r.Players); j++ {
				r.Players[j].PlayerID = j
			}
			break
		}
	}
	r.LastActive = time.Now()
}

func (r *Room) FindPlayer(clientID string) *PlayerInfo {
	for i := range r.Players {
		if r.Players[i].ClientID == clientID {
			return &r.Players[i]
		}
	}
	return nil
}

func (r *Room) StartGame() bool {
	if r.Phase != PhaseWaiting || len(r.Players) < 2 {
		return false
	}

	players := make([]game.Player, len(r.Players))
	for i, pi := range r.Players {
		players[i] = game.NewPlayer(pi.PlayerID, pi.Name)
	}

	r.GameState = game.NewGameState(BoardRows, BoardCols, players)
	r.Phase = PhasePlaying
	r.LastActive = time.Now()
	return true
}

func (r *Room) IsEmpty() bool {
	for _, p := range r.Players {
		if !p.IsAI {
			return false
		}
	}
	return len(r.Players) == 0 || allAI(r.Players)
}

func allAI(players []PlayerInfo) bool {
	for _, p := range players {
		if !p.IsAI {
			return false
		}
	}
	return true
}

// PlayerIDs returns just the client IDs of human players.
func (r *Room) HumanClientIDs() []string {
	var ids []string
	for _, p := range r.Players {
		if !p.IsAI {
			ids = append(ids, p.ClientID)
		}
	}
	return ids
}
