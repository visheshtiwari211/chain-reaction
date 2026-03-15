package game

// Player represents a player in the game.
type Player struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Alive bool   `json:"alive"`
}

var PlayerColors = []string{
	"#E53935", // Red
	"#1E88E5", // Blue
	"#43A047", // Green
	"#FDD835", // Yellow
}

func NewPlayer(id int, name string) Player {
	color := ""
	if id >= 0 && id < len(PlayerColors) {
		color = PlayerColors[id]
	}
	return Player{
		ID:    id,
		Name:  name,
		Color: color,
		Alive: true,
	}
}
