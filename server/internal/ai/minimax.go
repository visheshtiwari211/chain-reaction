package ai

import (
	"math/rand"
	"time"

	"github.com/visheshtiwari/chain_reaction/server/internal/game"
)

// MinimaxAI uses minimax with alpha-beta pruning.
type MinimaxAI struct {
	MaxDepth int
}

func (m *MinimaxAI) Name() string { return "Minimax" }

func (m *MinimaxAI) ChooseMove(state *game.GameState, playerID int) (int, int) {
	deadline := time.Now().Add(2 * time.Second)
	bestScore := -1 << 30
	var bestMoves [][2]int

	// Collect valid moves
	var moves [][2]int
	for r := 0; r < state.Board.Rows; r++ {
		for c := 0; c < state.Board.Cols; c++ {
			cell := state.Board.Cells[r][c]
			if cell.OwnerID == -1 || cell.OwnerID == playerID {
				moves = append(moves, [2]int{r, c})
			}
		}
	}

	// Shuffle for variety
	rand.Shuffle(len(moves), func(i, j int) { moves[i], moves[j] = moves[j], moves[i] })

	for _, mv := range moves {
		if time.Now().After(deadline) {
			break
		}

		board, _ := game.PlaceOrb(state.Board, mv[0], mv[1], playerID)
		score := m.minimax(board, state.Players, playerID, m.MaxDepth-1, -1<<30, 1<<30, false, deadline)

		if score > bestScore {
			bestScore = score
			bestMoves = [][2]int{mv}
		} else if score == bestScore {
			bestMoves = append(bestMoves, mv)
		}
	}

	if len(bestMoves) == 0 {
		return moves[0][0], moves[0][1]
	}

	pick := bestMoves[rand.Intn(len(bestMoves))]
	return pick[0], pick[1]
}

func (m *MinimaxAI) minimax(board *game.Board, players []game.Player, aiPlayerID int, depth int, alpha, beta int, maximizing bool, deadline time.Time) int {
	if depth == 0 || time.Now().After(deadline) {
		return evaluateBoard(board, aiPlayerID, players)
	}

	// Determine current player
	var currentPlayerID int
	if maximizing {
		currentPlayerID = aiPlayerID
	} else {
		// Simple: pick first alive opponent
		for _, p := range players {
			if p.ID != aiPlayerID && p.Alive {
				currentPlayerID = p.ID
				break
			}
		}
	}

	// Collect valid moves for current player
	var moves [][2]int
	for r := 0; r < board.Rows; r++ {
		for c := 0; c < board.Cols; c++ {
			cell := board.Cells[r][c]
			if cell.OwnerID == -1 || cell.OwnerID == currentPlayerID {
				moves = append(moves, [2]int{r, c})
			}
		}
	}

	// Prioritize cells near critical mass for pruning efficiency
	if len(moves) > 15 {
		moves = moves[:15] // Limit branching
	}

	if maximizing {
		maxEval := -1 << 30
		for _, mv := range moves {
			if time.Now().After(deadline) {
				break
			}
			newBoard, _ := game.PlaceOrb(board, mv[0], mv[1], currentPlayerID)
			eval := m.minimax(newBoard, players, aiPlayerID, depth-1, alpha, beta, false, deadline)
			if eval > maxEval {
				maxEval = eval
			}
			if eval > alpha {
				alpha = eval
			}
			if beta <= alpha {
				break
			}
		}
		return maxEval
	}

	minEval := 1 << 30
	for _, mv := range moves {
		if time.Now().After(deadline) {
			break
		}
		newBoard, _ := game.PlaceOrb(board, mv[0], mv[1], currentPlayerID)
		eval := m.minimax(newBoard, players, aiPlayerID, depth-1, alpha, beta, true, deadline)
		if eval < minEval {
			minEval = eval
		}
		if eval < beta {
			beta = eval
		}
		if beta <= alpha {
			break
		}
	}
	return minEval
}
