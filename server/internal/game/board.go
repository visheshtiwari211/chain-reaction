package game

// Cell represents a single cell on the board.
type Cell struct {
	Orbs    int `json:"orbs"`
	OwnerID int `json:"owner_id"` // -1 means unowned
}

// Board represents the game board grid.
type Board struct {
	Rows  int      `json:"rows"`
	Cols  int      `json:"cols"`
	Cells [][]Cell `json:"cells"`
}

func NewBoard(rows, cols int) *Board {
	cells := make([][]Cell, rows)
	for r := range cells {
		cells[r] = make([]Cell, cols)
		for c := range cells[r] {
			cells[r][c] = Cell{Orbs: 0, OwnerID: -1}
		}
	}
	return &Board{Rows: rows, Cols: cols, Cells: cells}
}

// CriticalMass returns the critical mass for a cell at (row, col).
// Corners: 2, Edges: 3, Middle: 4
func (b *Board) CriticalMass(row, col int) int {
	neighbors := 0
	for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		nr, nc := row+d[0], col+d[1]
		if nr >= 0 && nr < b.Rows && nc >= 0 && nc < b.Cols {
			neighbors++
		}
	}
	return neighbors
}

// Neighbors returns the valid neighboring positions.
func (b *Board) Neighbors(row, col int) [][2]int {
	var result [][2]int
	for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		nr, nc := row+d[0], col+d[1]
		if nr >= 0 && nr < b.Rows && nc >= 0 && nc < b.Cols {
			result = append(result, [2]int{nr, nc})
		}
	}
	return result
}

// Clone creates a deep copy of the board.
func (b *Board) Clone() *Board {
	nb := NewBoard(b.Rows, b.Cols)
	for r := 0; r < b.Rows; r++ {
		for c := 0; c < b.Cols; c++ {
			nb.Cells[r][c] = b.Cells[r][c]
		}
	}
	return nb
}

// CountOrbs returns the total orb count for a given player.
func (b *Board) CountOrbs(playerID int) int {
	count := 0
	for r := 0; r < b.Rows; r++ {
		for c := 0; c < b.Cols; c++ {
			if b.Cells[r][c].OwnerID == playerID {
				count += b.Cells[r][c].Orbs
			}
		}
	}
	return count
}
