package protocol

// Client -> Server message types
const (
	MsgSetUsername = "set_username"
	MsgCreateRoom  = "create_room"
	MsgJoinRoom    = "join_room"
	MsgAddAI       = "add_ai"
	MsgStartGame   = "start_game"
	MsgPlaceOrb    = "place_orb"
	MsgChat        = "chat"
	MsgLeaveRoom   = "leave_room"
	MsgRematch     = "rematch"
)

// Server -> Client message types
const (
	MsgRoomCreated  = "room_created"
	MsgRoomJoined   = "room_joined"
	MsgPlayerJoined = "player_joined"
	MsgPlayerLeft   = "player_left"
	MsgGameStarted  = "game_started"
	MsgMoveResult   = "move_result"
	MsgGameOver     = "game_over"
	MsgChatMsg      = "chat_msg"
	MsgError        = "error"
	MsgRoomState    = "room_state"
)
