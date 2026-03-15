package game

import "fmt"

// ValidateMove checks if a player can place an orb at (row, col).
func ValidateMove(state *GameState, playerID, row, col int) error {
	if state.Phase != PhasePlaying {
		return fmt.Errorf("game is not in playing phase")
	}

	if state.CurrentPlayer().ID != playerID {
		return fmt.Errorf("not your turn")
	}

	if row < 0 || row >= state.Board.Rows || col < 0 || col >= state.Board.Cols {
		return fmt.Errorf("position (%d, %d) is out of bounds", row, col)
	}

	cell := state.Board.Cells[row][col]
	if cell.OwnerID != -1 && cell.OwnerID != playerID {
		return fmt.Errorf("cell (%d, %d) belongs to another player", row, col)
	}

	return nil
}
