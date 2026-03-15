package game

import "testing"

func TestCriticalMass(t *testing.T) {
	b := NewBoard(9, 6)

	tests := []struct {
		row, col, expected int
		label              string
	}{
		{0, 0, 2, "top-left corner"},
		{0, 5, 2, "top-right corner"},
		{8, 0, 2, "bottom-left corner"},
		{8, 5, 2, "bottom-right corner"},
		{0, 3, 3, "top edge"},
		{4, 0, 3, "left edge"},
		{8, 3, 3, "bottom edge"},
		{4, 5, 3, "right edge"},
		{4, 3, 4, "middle"},
	}

	for _, tt := range tests {
		got := b.CriticalMass(tt.row, tt.col)
		if got != tt.expected {
			t.Errorf("%s (%d,%d): expected %d, got %d", tt.label, tt.row, tt.col, tt.expected, got)
		}
	}
}

func TestPlaceOrbNoExplosion(t *testing.T) {
	b := NewBoard(3, 3)
	b, snaps := PlaceOrb(b, 1, 1, 0) // center, critical mass = 4

	if len(snaps) != 0 {
		t.Errorf("expected no explosions, got %d", len(snaps))
	}
	if b.Cells[1][1].Orbs != 1 || b.Cells[1][1].OwnerID != 0 {
		t.Errorf("cell should have 1 orb owned by player 0")
	}
}

func TestCornerExplosion(t *testing.T) {
	b := NewBoard(3, 3)
	// Place 1 orb at corner (0,0) - critical mass = 2
	b.Cells[0][0] = Cell{Orbs: 1, OwnerID: 0}

	// Place another -> should explode
	b, snaps := PlaceOrb(b, 0, 0, 0)

	if len(snaps) == 0 {
		t.Fatal("expected at least one explosion snapshot")
	}

	// Corner should be empty after explosion
	if b.Cells[0][0].Orbs != 0 {
		t.Errorf("corner should be empty, got %d orbs", b.Cells[0][0].Orbs)
	}

	// Neighbors (0,1) and (1,0) should each have 1 orb
	if b.Cells[0][1].Orbs != 1 || b.Cells[0][1].OwnerID != 0 {
		t.Errorf("(0,1) should have 1 orb owned by 0, got %d orbs owner %d", b.Cells[0][1].Orbs, b.Cells[0][1].OwnerID)
	}
	if b.Cells[1][0].Orbs != 1 || b.Cells[1][0].OwnerID != 0 {
		t.Errorf("(1,0) should have 1 orb owned by 0, got %d orbs owner %d", b.Cells[1][0].Orbs, b.Cells[1][0].OwnerID)
	}
}

func TestChainReaction(t *testing.T) {
	b := NewBoard(3, 3)
	// Set up a chain: corner (0,0)=1, edge (0,1)=2
	b.Cells[0][0] = Cell{Orbs: 1, OwnerID: 0}
	b.Cells[0][1] = Cell{Orbs: 2, OwnerID: 0}

	// Placing at (0,0) causes explosion -> (0,1) goes to 3 which is critical for edge -> chain
	b, snaps := PlaceOrb(b, 0, 0, 0)

	if len(snaps) < 2 {
		t.Errorf("expected at least 2 explosion steps (chain reaction), got %d", len(snaps))
	}
}

func TestCapture(t *testing.T) {
	b := NewBoard(3, 3)
	// Player 1 has an orb at (0,1)
	b.Cells[0][1] = Cell{Orbs: 1, OwnerID: 1}
	// Player 0 fills corner (0,0) to explode
	b.Cells[0][0] = Cell{Orbs: 1, OwnerID: 0}

	b, _ = PlaceOrb(b, 0, 0, 0)

	// (0,1) should now be captured by player 0 with 2 orbs
	if b.Cells[0][1].OwnerID != 0 {
		t.Errorf("(0,1) should be captured by player 0, owned by %d", b.Cells[0][1].OwnerID)
	}
	if b.Cells[0][1].Orbs != 2 {
		t.Errorf("(0,1) should have 2 orbs, got %d", b.Cells[0][1].Orbs)
	}
}

func TestElimination(t *testing.T) {
	players := []Player{
		NewPlayer(0, "Alice"),
		NewPlayer(1, "Bob"),
	}
	gs := NewGameState(3, 3, players)

	// Give each player one initial move
	// Player 0 places at (0,0)
	gs.MakeMove(0, 0, 0)
	// Player 1 places at (2,2)
	gs.MakeMove(1, 2, 2)

	// Now set up player 0 to capture player 1's only orb
	// Put player 0's orb next to player 1 at (2,1) with 2 orbs (edge critical mass = 3)
	gs.Board.Cells[2][1] = Cell{Orbs: 2, OwnerID: 0}

	// Player 0 places at (2,1) -> explodes -> captures (2,2)
	snaps, err := gs.MakeMove(0, 2, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_ = snaps

	if gs.Phase != PhaseFinished {
		t.Errorf("game should be finished, phase is %s", gs.Phase)
	}
	if gs.Winner != 0 {
		t.Errorf("player 0 should win, winner is %d", gs.Winner)
	}
}

func TestValidateMove(t *testing.T) {
	players := []Player{
		NewPlayer(0, "Alice"),
		NewPlayer(1, "Bob"),
	}
	gs := NewGameState(3, 3, players)

	// Wrong player
	err := ValidateMove(gs, 1, 0, 0)
	if err == nil {
		t.Error("should reject move from wrong player")
	}

	// Out of bounds
	err = ValidateMove(gs, 0, -1, 0)
	if err == nil {
		t.Error("should reject out of bounds")
	}

	// Cell owned by opponent
	gs.Board.Cells[1][1] = Cell{Orbs: 1, OwnerID: 1}
	err = ValidateMove(gs, 0, 1, 1)
	if err == nil {
		t.Error("should reject placing on opponent's cell")
	}

	// Valid move
	err = ValidateMove(gs, 0, 0, 0)
	if err != nil {
		t.Errorf("should accept valid move: %v", err)
	}
}
