package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"nhooyr.io/websocket"

	aiPkg "github.com/visheshtiwari/chain_reaction/server/internal/ai"
	"github.com/visheshtiwari/chain_reaction/server/internal/room"
	"github.com/visheshtiwari/chain_reaction/server/internal/ws"
	"github.com/visheshtiwari/chain_reaction/server/pkg/protocol"
)

var (
	hub         *ws.Hub
	roomManager *room.Manager
)

func main() {
	roomManager = room.NewManager()
	hub = ws.NewHub(handleMessage, handleDisconnect)
	go hub.Run()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("/ws", handleWebSocket)

	// Serve Flutter web build if the directory exists
	webDir := os.Getenv("WEB_DIR")
	if webDir == "" {
		webDir = "../client/build/web"
	}
	if info, err := os.Stat(webDir); err == nil && info.IsDir() {
		log.Printf("Serving web UI from %s", webDir)
		fs := http.FileServer(http.Dir(webDir))
		mux.Handle("/", fs)
	} else {
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Chain Reaction server running. Build Flutter web to play."))
		})
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // Allow all origins for dev
	})
	if err != nil {
		log.Printf("websocket accept error: %v", err)
		return
	}

	clientID := uuid.New().String()
	client := ws.NewClient(clientID, conn, hub)
	hub.Register <- client

	ctx := context.Background()
	go client.WritePump(ctx)
	client.ReadPump(ctx)
}

func handleMessage(client *ws.Client, data []byte) {
	env, err := ws.ParseEnvelope(data)
	if err != nil {
		sendError(client, "invalid message format")
		return
	}

	switch env.Type {
	case protocol.MsgSetUsername:
		handleSetUsername(client, env.Data)
	case protocol.MsgCreateRoom:
		handleCreateRoom(client)
	case protocol.MsgJoinRoom:
		handleJoinRoom(client, env.Data)
	case protocol.MsgAddAI:
		handleAddAI(client, env.Data)
	case protocol.MsgStartGame:
		handleStartGame(client)
	case protocol.MsgPlaceOrb:
		handlePlaceOrb(client, env.Data)
	case protocol.MsgChat:
		handleChat(client, env.Data)
	case protocol.MsgLeaveRoom:
		handleLeaveRoom(client)
	case protocol.MsgRematch:
		handleRematch(client)
	default:
		sendError(client, fmt.Sprintf("unknown message type: %s", env.Type))
	}
}

func handleDisconnect(client *ws.Client) {
	if client.RoomCode != "" {
		r := roomManager.GetRoom(client.RoomCode)
		if r != nil {
			r.Lock()
			r.RemovePlayer(client.ID)
			empty := r.IsEmpty()
			r.Unlock()

			if empty {
				roomManager.RemoveRoom(client.RoomCode)
			} else {
				broadcastRoomState(r)
				broadcastToRoom(r, protocol.MsgPlayerLeft, map[string]interface{}{
					"player_name": client.Username,
				})
			}
		}
	}
}

// --- Handlers ---

func handleSetUsername(client *ws.Client, data json.RawMessage) {
	var req struct {
		Username string `json:"username"`
	}
	if err := json.Unmarshal(data, &req); err != nil || strings.TrimSpace(req.Username) == "" {
		sendError(client, "invalid username")
		return
	}
	client.Username = strings.TrimSpace(req.Username)
	sendMsg(client, protocol.MsgRoomState, map[string]interface{}{"username": client.Username})
}

func handleCreateRoom(client *ws.Client) {
	if client.Username == "" {
		sendError(client, "set username first")
		return
	}
	if client.RoomCode != "" {
		sendError(client, "already in a room")
		return
	}

	r := roomManager.CreateRoom(client.ID, client.Username)
	client.RoomCode = r.Code
	client.PlayerID = 0

	sendMsg(client, protocol.MsgRoomCreated, map[string]interface{}{
		"room_code": r.Code,
		"player_id": 0,
	})
	broadcastRoomState(r)
}

func handleJoinRoom(client *ws.Client, data json.RawMessage) {
	if client.Username == "" {
		sendError(client, "set username first")
		return
	}
	if client.RoomCode != "" {
		sendError(client, "already in a room")
		return
	}

	var req struct {
		RoomCode string `json:"room_code"`
	}
	if err := json.Unmarshal(data, &req); err != nil {
		sendError(client, "invalid request")
		return
	}

	code := strings.ToUpper(strings.TrimSpace(req.RoomCode))
	r := roomManager.GetRoom(code)
	if r == nil {
		sendError(client, "room not found")
		return
	}

	r.Lock()
	playerID, ok := r.AddPlayer(client.ID, client.Username)
	r.Unlock()

	if !ok {
		sendError(client, "room is full or game already started")
		return
	}

	client.RoomCode = code
	client.PlayerID = playerID

	sendMsg(client, protocol.MsgRoomJoined, map[string]interface{}{
		"room_code": code,
		"player_id": playerID,
	})

	broadcastToRoom(r, protocol.MsgPlayerJoined, map[string]interface{}{
		"player_name": client.Username,
		"player_id":   playerID,
	})
	broadcastRoomState(r)
}

func handleAddAI(client *ws.Client, data json.RawMessage) {
	r := getClientRoom(client)
	if r == nil {
		return
	}
	if r.HostID != client.ID {
		sendError(client, "only the host can add AI")
		return
	}

	var req struct {
		AIType string `json:"ai_type"`
	}
	json.Unmarshal(data, &req)

	r.Lock()
	_, ok := r.AddAI(req.AIType)
	r.Unlock()

	if !ok {
		sendError(client, "cannot add AI (room full or game started)")
		return
	}

	broadcastRoomState(r)
}

func handleStartGame(client *ws.Client) {
	r := getClientRoom(client)
	if r == nil {
		return
	}
	if r.HostID != client.ID {
		sendError(client, "only the host can start the game")
		return
	}

	r.Lock()
	ok := r.StartGame()
	r.Unlock()

	if !ok {
		sendError(client, "cannot start game (need at least 2 players)")
		return
	}

	r.RLock()
	broadcastToRoom(r, protocol.MsgGameStarted, map[string]interface{}{
		"board":   r.GameState.Board,
		"players": r.GameState.Players,
		"turn":    r.GameState.Turn,
	})
	r.RUnlock()
}

func handlePlaceOrb(client *ws.Client, data json.RawMessage) {
	r := getClientRoom(client)
	if r == nil {
		return
	}

	var req struct {
		Row int `json:"row"`
		Col int `json:"col"`
	}
	if err := json.Unmarshal(data, &req); err != nil {
		sendError(client, "invalid move data")
		return
	}

	r.Lock()
	if r.GameState == nil || r.Phase != room.PhasePlaying {
		r.Unlock()
		sendError(client, "game not in progress")
		return
	}

	snapshots, err := r.GameState.MakeMove(client.PlayerID, req.Row, req.Col)
	if err != nil {
		r.Unlock()
		sendError(client, err.Error())
		return
	}

	gs := r.GameState

	moveResult := map[string]interface{}{
		"row":       req.Row,
		"col":       req.Col,
		"player_id": client.PlayerID,
		"board":     gs.Board,
		"snapshots": snapshots,
		"turn":      gs.Turn,
		"players":   gs.Players,
	}

	gameOver := gs.Phase == "finished"
	winner := gs.Winner
	r.Unlock()

	broadcastToRoom(r, protocol.MsgMoveResult, moveResult)

	if gameOver {
		r.Lock()
		r.Phase = room.PhaseFinished
		r.Unlock()
		broadcastToRoom(r, protocol.MsgGameOver, map[string]interface{}{
			"winner_id": winner,
		})
	} else {
		// Check if next player is AI
		go checkAndPlayAI(r)
	}
}

func handleChat(client *ws.Client, data json.RawMessage) {
	r := getClientRoom(client)
	if r == nil {
		return
	}

	var req struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(data, &req); err != nil || strings.TrimSpace(req.Message) == "" {
		return
	}

	broadcastToRoom(r, protocol.MsgChatMsg, map[string]interface{}{
		"sender":  client.Username,
		"message": strings.TrimSpace(req.Message),
	})
}

func handleLeaveRoom(client *ws.Client) {
	if client.RoomCode == "" {
		return
	}

	r := roomManager.GetRoom(client.RoomCode)
	if r == nil {
		client.RoomCode = ""
		return
	}

	r.Lock()
	r.RemovePlayer(client.ID)
	empty := r.IsEmpty()
	r.Unlock()

	broadcastToRoom(r, protocol.MsgPlayerLeft, map[string]interface{}{
		"player_name": client.Username,
	})

	if empty {
		roomManager.RemoveRoom(client.RoomCode)
	} else {
		broadcastRoomState(r)
	}

	client.RoomCode = ""
	client.PlayerID = -1
}

func handleRematch(client *ws.Client) {
	r := getClientRoom(client)
	if r == nil {
		return
	}

	r.Lock()
	if r.Phase != room.PhaseFinished {
		r.Unlock()
		sendError(client, "game not finished")
		return
	}

	ok := r.StartGame()
	r.Unlock()

	if !ok {
		sendError(client, "cannot start rematch")
		return
	}

	r.RLock()
	broadcastToRoom(r, protocol.MsgGameStarted, map[string]interface{}{
		"board":   r.GameState.Board,
		"players": r.GameState.Players,
		"turn":    r.GameState.Turn,
	})
	r.RUnlock()
}

// --- AI ---

func checkAndPlayAI(r *room.Room) {
	time.Sleep(800 * time.Millisecond) // Artificial delay

	r.Lock()
	if r.GameState == nil || r.Phase != room.PhasePlaying {
		r.Unlock()
		return
	}

	currentTurn := r.GameState.Turn
	if currentTurn >= len(r.Players) {
		r.Unlock()
		return
	}

	player := r.Players[currentTurn]
	if !player.IsAI {
		r.Unlock()
		return
	}

	aiEngine := aiPkg.NewAI(player.AIType)
	row, col := aiEngine.ChooseMove(r.GameState, player.PlayerID)

	snapshots, err := r.GameState.MakeMove(player.PlayerID, row, col)
	if err != nil {
		r.Unlock()
		log.Printf("AI move error: %v", err)
		return
	}

	gs := r.GameState
	moveResult := map[string]interface{}{
		"row":       row,
		"col":       col,
		"player_id": player.PlayerID,
		"board":     gs.Board,
		"snapshots": snapshots,
		"turn":      gs.Turn,
		"players":   gs.Players,
	}

	gameOver := gs.Phase == "finished"
	winner := gs.Winner

	if gameOver {
		r.Phase = room.PhaseFinished
	}
	r.Unlock()

	broadcastToRoom(r, protocol.MsgMoveResult, moveResult)

	if gameOver {
		broadcastToRoom(r, protocol.MsgGameOver, map[string]interface{}{
			"winner_id": winner,
		})
	} else {
		// Chain AI turns
		go checkAndPlayAI(r)
	}
}

// --- Helpers ---

func getClientRoom(client *ws.Client) *room.Room {
	if client.RoomCode == "" {
		sendError(client, "not in a room")
		return nil
	}
	r := roomManager.GetRoom(client.RoomCode)
	if r == nil {
		sendError(client, "room not found")
		return nil
	}
	return r
}

func sendMsg(client *ws.Client, msgType string, data interface{}) {
	msg, err := ws.NewEnvelope(msgType, data)
	if err != nil {
		log.Printf("marshal error: %v", err)
		return
	}
	client.SendMessage(msg)
}

func sendError(client *ws.Client, message string) {
	sendMsg(client, protocol.MsgError, map[string]interface{}{"message": message})
}

func broadcastToRoom(r *room.Room, msgType string, data interface{}) {
	msg, err := ws.NewEnvelope(msgType, data)
	if err != nil {
		return
	}

	r.RLock()
	clientIDs := r.HumanClientIDs()
	r.RUnlock()

	for _, cid := range clientIDs {
		c := hub.GetClient(cid)
		if c != nil {
			c.SendMessage(msg)
		}
	}
}

func broadcastRoomState(r *room.Room) {
	r.RLock()
	state := map[string]interface{}{
		"code":    r.Code,
		"host_id": r.HostID,
		"players": r.Players,
		"phase":   r.Phase,
	}
	r.RUnlock()

	broadcastToRoom(r, protocol.MsgRoomState, state)
}
