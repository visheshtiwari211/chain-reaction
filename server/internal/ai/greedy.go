package ai

import (
	"math/rand"

	"github.com/visheshtiwari/chain_reaction/server/internal/game"
)

// GreedyAI picks the move that maximizes orb advantage after one step.
type GreedyAI struct{}

func (g *GreedyAI) Name() string { return "Greedy" }

func (g *GreedyAI) ChooseMove(state *game.GameState, playerID int) (int, int) {
	bestScore := -1 << 30
	var bestMoves [][2]int

	for r := 0; r < state.Board.Rows; r++ {
		for c := 0; c < state.Board.Cols; c++ {
			cell := state.Board.Cells[r][c]
			if cell.OwnerID != -1 && cell.OwnerID != playerID {
				continue
			}

			board, _ := game.PlaceOrb(state.Board, r, c, playerID)
			score := evaluateBoard(board, playerID, state.Players)

			if score > bestScore {
				bestScore = score
				bestMoves = [][2]int{{r, c}}
			} else if score == bestScore {
				bestMoves = append(bestMoves, [2]int{r, c})
			}
		}
	}

	if len(bestMoves) == 0 {
		// Fallback: pick any empty or own cell
		for r := 0; r < state.Board.Rows; r++ {
			for c := 0; c < state.Board.Cols; c++ {
				cell := state.Board.Cells[r][c]
				if cell.OwnerID == -1 || cell.OwnerID == playerID {
					return r, c
				}
			}
		}
	}

	pick := bestMoves[rand.Intn(len(bestMoves))]
	return pick[0], pick[1]
}

func evaluateBoard(board *game.Board, playerID int, players []game.Player) int {
	myOrbs := board.CountOrbs(playerID)
	enemyOrbs := 0
	for _, p := range players {
		if p.ID != playerID && p.Alive {
			enemyOrbs += board.CountOrbs(p.ID)
		}
	}

	// Bonus for cells near critical mass (threatening)
	threatBonus := 0
	for r := 0; r < board.Rows; r++ {
		for c := 0; c < board.Cols; c++ {
			cell := board.Cells[r][c]
			if cell.OwnerID == playerID && cell.Orbs == board.CriticalMass(r, c)-1 {
				threatBonus += 2
			}
		}
	}

	return myOrbs - enemyOrbs + threatBonus
}
