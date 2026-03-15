package game

// ExplodedCell records which cells exploded in a step.
type ExplodedCell struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

// Snapshot represents the board state after one explosion step.
type Snapshot struct {
	Board    *Board         `json:"board"`
	Exploded []ExplodedCell `json:"exploded"`
}

// PlaceOrb places an orb for the given player and resolves all chain reactions.
// Returns the final board and a slice of intermediate snapshots for animation.
func PlaceOrb(board *Board, row, col, playerID int) (*Board, []Snapshot) {
	b := board.Clone()
	b.Cells[row][col].Orbs++
	b.Cells[row][col].OwnerID = playerID

	var snapshots []Snapshot

	for {
		// Find all cells at or above critical mass
		var toExplode []ExplodedCell
		for r := 0; r < b.Rows; r++ {
			for c := 0; c < b.Cols; c++ {
				if b.Cells[r][c].Orbs >= b.CriticalMass(r, c) {
					toExplode = append(toExplode, ExplodedCell{Row: r, Col: c})
				}
			}
		}

		if len(toExplode) == 0 {
			break
		}

		// Process all explosions simultaneously (BFS level)
		for _, ec := range toExplode {
			mass := b.CriticalMass(ec.Row, ec.Col)
			b.Cells[ec.Row][ec.Col].Orbs -= mass
			if b.Cells[ec.Row][ec.Col].Orbs == 0 {
				b.Cells[ec.Row][ec.Col].OwnerID = -1
			}

			for _, n := range b.Neighbors(ec.Row, ec.Col) {
				b.Cells[n[0]][n[1]].Orbs++
				b.Cells[n[0]][n[1]].OwnerID = playerID // Capture
			}
		}

		snapshots = append(snapshots, Snapshot{
			Board:    b.Clone(),
			Exploded: toExplode,
		})

		// Safety: prevent infinite loops (theoretical max for 9x6)
		if len(snapshots) > 200 {
			break
		}
	}

	return b, snapshots
}
