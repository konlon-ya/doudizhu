package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"doudizhu/game"
	"doudizhu/websocket"
)

// GameServer 游戏服务器
type GameServer struct {
	hub          *websocket.Hub
	games        map[string]*game.Game // 所有游戏房间
	playerGames  map[string]string     // 玩家ID -> 游戏ID映射
	mu           sync.RWMutex          // 读写锁
}

// NewGameServer 创建游戏服务器
func NewGameServer() *GameServer {
	return &GameServer{
		hub:         websocket.NewHub(),
		games:       make(map[string]*game.Game),
		playerGames: make(map[string]string),
	}
}

// handleMessage 处理客户端消息
func (s *GameServer) handleMessage(client *websocket.Client, message []byte) {
	var msg websocket.Message
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Printf("解析消息失败: %v", err)
		return
	}

	log.Printf("收到消息 - 类型: %s, 客户端: %s", msg.Type, client.ID)

	// 根据消息类型处理
	switch msg.Type {
	case "create_game":
		s.handleCreateGame(client, msg.Data)
	case "join_game":
		s.handleJoinGame(client, msg.Data)
	case "start_game":
		s.handleStartGame(client, msg.Data)
	case "play_cards":
		s.handlePlayCards(client, msg.Data)
	case "pass":
		s.handlePass(client, msg.Data)
	default:
		log.Printf("未知消息类型: %s", msg.Type)
	}
}

// handlePlayerDisconnect 处理玩家断开连接
func (s *GameServer) handlePlayerDisconnect(clientID string) {
	s.mu.Lock()
	gameID, exists := s.playerGames[clientID]
	if !exists {
		s.mu.Unlock()
		return
	}
	
	g, gameExists := s.games[gameID]
	if !gameExists {
		s.mu.Unlock()
		return
	}
	
	// 找到断开的玩家
	var disconnectedPlayer *game.Player
	for _, player := range g.Players {
		if player.ID == clientID {
			disconnectedPlayer = player
			break
		}
	}
	
	// 通知其他玩家
	if disconnectedPlayer != nil {
		for _, player := range g.Players {
			if player.ID != clientID {
				s.hub.SendToClient(player.ID, mustMarshal(websocket.Message{
					Type: "player_disconnected",
					Data: mustMarshal(map[string]string{
						"player_name": disconnectedPlayer.Name,
						"message":     disconnectedPlayer.Name + " 已退出游戏，房间关闭",
					}),
				}))
			}
		}
	}
	
	// 清理游戏
	delete(s.games, gameID)
	for _, player := range g.Players {
		delete(s.playerGames, player.ID)
	}
	s.mu.Unlock()
	
	log.Printf("玩家 %s 断开，游戏 %s 已关闭", clientID, gameID)
}

// handleCreateGame 处理创建游戏请求
func (s *GameServer) handleCreateGame(client *websocket.Client, data json.RawMessage) {
	gameID := generateID()
	g := game.NewGame(gameID)

	s.mu.Lock()
	s.games[gameID] = g
	s.mu.Unlock()

	// 发送游戏ID给客户端
	client.SendJSON("game_created", map[string]string{
		"game_id": gameID,
	})

	log.Printf("创建游戏: %s", gameID)
}

// handleJoinGame 处理加入游戏请求
func (s *GameServer) handleJoinGame(client *websocket.Client, data json.RawMessage) {
	var req struct {
		GameID string `json:"game_id"`
		Name   string `json:"name"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		log.Printf("解析加入游戏请求失败: %v", err)
		return
	}

	s.mu.RLock()
	g, exists := s.games[req.GameID]
	s.mu.RUnlock()

	if !exists {
		client.SendJSON("error", map[string]string{
			"message": "游戏不存在",
		})
		return
	}

	// 创建玩家
	player := &game.Player{
		ID:   client.ID,
		Name: req.Name,
		IsAI: false,
	}

	// 添加玩家到游戏
	if !g.AddPlayer(player) {
		client.SendJSON("error", map[string]string{
			"message": "游戏已满",
		})
		return
	}

	// 记录玩家所在游戏
	s.mu.Lock()
	s.playerGames[client.ID] = req.GameID
	s.mu.Unlock()

	// 通知所有玩家更新玩家数
	for _, p := range g.Players {
		s.hub.SendToClient(p.ID, mustMarshal(websocket.Message{
			Type: "player_joined",
			Data: mustMarshal(map[string]interface{}{
				"game_id":      req.GameID,
				"player_count": len(g.Players),
				"players":      g.Players,
			}),
		}))
	}

	// 如果3个玩家都到齐，自动开始游戏
	if len(g.Players) == 3 {
		log.Printf("游戏 %s 人数已满，自动开始", req.GameID)
		time.Sleep(1 * time.Second) // 延迟1秒让玩家看到提示
		
		// 开始游戏（发牌）
		g.Start()

		// 通知所有玩家游戏开始
		for _, player := range g.Players {
			s.sendGameState(player.ID, g)
		}
	}

	log.Printf("玩家 %s 加入游戏 %s", req.Name, req.GameID)
}

// handleStartGame 处理开始游戏请求
func (s *GameServer) handleStartGame(client *websocket.Client, data json.RawMessage) {
	var req struct {
		GameID string `json:"game_id"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		log.Printf("解析开始游戏请求失败: %v", err)
		return
	}

	s.mu.RLock()
	g, exists := s.games[req.GameID]
	s.mu.RUnlock()

	if !exists {
		client.SendJSON("error", map[string]string{
			"message": "游戏不存在",
		})
		return
	}

	// 开始游戏（发牌）
	g.Start()

	// 通知所有玩家游戏开始
	for _, player := range g.Players {
		// 发送游戏状态给每个玩家
		s.sendGameState(player.ID, g)
	}

	log.Printf("游戏 %s 开始", req.GameID)
}

// handlePlayCards 处理出牌请求
func (s *GameServer) handlePlayCards(client *websocket.Client, data json.RawMessage) {
	var req struct {
		GameID string       `json:"game_id"`
		Cards  []game.Card `json:"cards"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		log.Printf("解析出牌请求失败: %v", err)
		return
	}

	s.mu.RLock()
	g, exists := s.games[req.GameID]
	s.mu.RUnlock()

	if !exists {
		client.SendJSON("error", map[string]string{
			"message": "游戏不存在",
		})
		return
	}

	// 找到玩家索引
	playerIdx := -1
	for i, player := range g.Players {
		if player.ID == client.ID {
			playerIdx = i
			break
		}
	}

	if playerIdx == -1 {
		client.SendJSON("error", map[string]string{
			"message": "玩家不在游戏中",
		})
		return
	}

	// 出牌
	log.Printf("玩家 %d 尝试出牌: %v, 当前手牌: %v", playerIdx, req.Cards, g.Players[playerIdx].Cards)
	if !g.PlayCards(playerIdx, req.Cards) {
		log.Printf("出牌失败 - 玩家 %d", playerIdx)
		client.SendJSON("error", map[string]string{
			"message": "出牌失败，请检查牌型或是否轮到你",
		})
		return
	}
	log.Printf("出牌成功 - 玩家 %d, 剩余手牌: %v", playerIdx, g.Players[playerIdx].Cards)

	// 通知所有玩家游戏状态更新
	for _, player := range g.Players {
		s.sendGameState(player.ID, g)
	}

	log.Printf("玩家 %s 出牌: %v", client.ID, req.Cards)
}

// handlePass 处理过牌请求
func (s *GameServer) handlePass(client *websocket.Client, data json.RawMessage) {
	var req struct {
		GameID string `json:"game_id"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		log.Printf("解析过牌请求失败: %v", err)
		return
	}

	s.mu.RLock()
	g, exists := s.games[req.GameID]
	s.mu.RUnlock()

	if !exists {
		client.SendJSON("error", map[string]string{
			"message": "游戏不存在",
		})
		return
	}

	// 找到玩家索引
	playerIdx := -1
	for i, player := range g.Players {
		if player.ID == client.ID {
			playerIdx = i
			break
		}
	}

	if playerIdx == -1 {
		client.SendJSON("error", map[string]string{
			"message": "玩家不在游戏中",
		})
		return
	}

	// 过牌
	if !g.Pass(playerIdx) {
		client.SendJSON("error", map[string]string{
			"message": "不能过牌",
		})
		return
	}

	// 通知所有玩家游戏状态更新
	for _, player := range g.Players {
		s.sendGameState(player.ID, g)
	}

	// 广播过牌动作
	playerName := g.Players[playerIdx].Name
	for _, player := range g.Players {
		s.hub.SendToClient(player.ID, mustMarshal(websocket.Message{
			Type: "game_state",
			Data: mustMarshal(map[string]interface{}{
				"action_log": playerName + " 选择不出",
			}),
		}))
	}

	log.Printf("玩家 %s 过牌", client.ID)
}

// sendGameState 发送游戏状态给指定玩家
func (s *GameServer) sendGameState(playerID string, g *game.Game) {
	// 找到玩家
	var currentPlayer *game.Player
	for _, player := range g.Players {
		if player.ID == playerID {
			currentPlayer = player
			break
		}
	}

	if currentPlayer == nil {
		return
	}

	// 构建游戏状态（只发送该玩家能看到的信息）
	state := map[string]interface{}{
		"game_id":      g.ID,
		"status":       g.Status,
		"my_cards":     currentPlayer.Cards,
		"landlord_idx": g.LandlordIdx,
		"current_turn": g.CurrentTurn,
		"last_play":    g.LastPlay,
		"last_player":  g.LastPlayer,
		"player_count": len(g.Players),
		"all_players":  g.Players, // 添加所有玩家信息
	}

	// 检查是否有获胜者
	for i, player := range g.Players {
		if len(player.Cards) == 0 {
			state["status"] = "finished"
			state["winner_idx"] = i
			break
		}
	}

	// 添加其他玩家的手牌数量（不显示具体牌）
	otherPlayers := make([]map[string]interface{}, 0)
	for i, player := range g.Players {
		if player.ID != playerID {
			otherPlayers = append(otherPlayers, map[string]interface{}{
				"index":      i,
				"name":       player.Name,
				"card_count": len(player.Cards),
			})
		}
	}
	state["other_players"] = otherPlayers

	// 发送状态
	s.hub.SendToClient(playerID, mustMarshal(websocket.Message{
		Type: "game_state",
		Data: mustMarshal(state),
	}))
}

// mustMarshal JSON序列化，失败则panic
func mustMarshal(v interface{}) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return data
}

// generateID 生成唯一ID（使用标准库）
func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func main() {
	// 创建游戏服务器
	server := NewGameServer()

	// 启动WebSocket Hub
	go server.hub.Run()

	// 设置路由
	http.HandleFunc("/ws", websocket.HandleWebSocket(server.hub, server.handleMessage))

	// 监听断开连接
	go func() {
		for {
			select {
			case client := <-server.hub.Unregister:
				server.handlePlayerDisconnect(client.ID)
			}
		}
	}()

	// 静态文件服务（前端页面）
	http.Handle("/", http.FileServer(http.Dir("../frontend")))

	// 启动HTTP服务器
	addr := ":8080"
	log.Printf("服务器启动在 http://localhost%s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
