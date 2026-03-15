package ai

import "github.com/visheshtiwari/chain_reaction/server/internal/game"

// AI is the interface for AI opponents.
type AI interface {
	ChooseMove(state *game.GameState, playerID int) (row, col int)
	Name() string
}

// NewAI creates an AI of the given type.
func NewAI(aiType string) AI {
	switch aiType {
	case "minimax":
		return &MinimaxAI{MaxDepth: 3}
	default:
		return &GreedyAI{}
	}
}
