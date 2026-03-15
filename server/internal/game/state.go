package game

type Phase string

const (
	PhaseWaiting  Phase = "waiting"
	PhasePlaying  Phase = "playing"
	PhaseFinished Phase = "finished"
)

// GameState manages the full state of a game.
type GameState struct {
	Board      *Board   `json:"board"`
	Players    []Player `json:"players"`
	Turn       int      `json:"turn"`       // index into Players
	Phase      Phase    `json:"phase"`
	Winner     int      `json:"winner"`     // player ID, -1 if none
	MoveCount  int      `json:"move_count"` // total moves made
}

func NewGameState(rows, cols int, players []Player) *GameState {
	return &GameState{
		Board:   NewBoard(rows, cols),
		Players: players,
		Turn:    0,
		Phase:   PhasePlaying,
		Winner:  -1,
	}
}

// CurrentPlayer returns the player whose turn it is.
func (gs *GameState) CurrentPlayer() Player {
	return gs.Players[gs.Turn]
}

// MakeMove validates and executes a move, then advances the turn.
// Returns snapshots for animation and any error.
func (gs *GameState) MakeMove(playerID, row, col int) ([]Snapshot, error) {
	if err := ValidateMove(gs, playerID, row, col); err != nil {
		return nil, err
	}

	board, snapshots := PlaceOrb(gs.Board, row, col, playerID)
	gs.Board = board
	gs.MoveCount++

	// Check elimination only after each player has had at least one turn
	if gs.MoveCount >= len(gs.Players) {
		gs.checkElimination()
	}

	if gs.Phase == PhasePlaying {
		gs.advanceTurn()
	}

	return snapshots, nil
}

// checkElimination marks players with 0 orbs as dead; detects winner.
func (gs *GameState) checkElimination() {
	aliveCount := 0
	lastAlive := -1

	for i := range gs.Players {
		if !gs.Players[i].Alive {
			continue
		}
		if gs.Board.CountOrbs(gs.Players[i].ID) == 0 {
			gs.Players[i].Alive = false
		}
		if gs.Players[i].Alive {
			aliveCount++
			lastAlive = gs.Players[i].ID
		}
	}

	if aliveCount == 1 {
		gs.Winner = lastAlive
		gs.Phase = PhaseFinished
	}
}

// advanceTurn moves to the next alive player.
func (gs *GameState) advanceTurn() {
	for i := 0; i < len(gs.Players); i++ {
		gs.Turn = (gs.Turn + 1) % len(gs.Players)
		if gs.Players[gs.Turn].Alive {
			return
		}
	}
}

// AlivePlayers returns the count of alive players.
func (gs *GameState) AlivePlayers() int {
	count := 0
	for _, p := range gs.Players {
		if p.Alive {
			count++
		}
	}
	return count
}
