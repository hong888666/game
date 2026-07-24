package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

// 地图节点
type MapNode struct {
	ID       int      `json:"id"`
	Position Position `json:"position"`
	Edges    []int    `json:"edges"` // 连接的节点ID列表
	IsEntry  bool     `json:"is_entry"`  // 入口（小偷起始点）
	IsExit   bool     `json:"is_exit"`   // 出口（捕快起始点）
}

// 位置坐标
type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// 游戏地图
type GameMap struct {
	Nodes []MapNode `json:"nodes"`
}

// 角色类型
type RoleType string

const (
	RoleThief   RoleType = "thief"   // 小偷（玩家）
	RoleCatcher RoleType = "catcher" // 捕快（NPC）
)

// 游戏角色
type GameCharacter struct {
	Role      RoleType  `json:"role"`
	NodeID    int       `json:"node_id"`
	IsAlive   bool      `json:"is_alive"`
}

// 游戏状态
type GameState struct {
	ID           string          `json:"id"`
	Map          GameMap         `json:"map"`
	Thief        GameCharacter   `json:"thief"`
	Catcher      GameCharacter   `json:"catcher"`
	CurrentTurn  RoleType        `json:"current_turn"` // 当前回合
	IsOver       bool            `json:"is_over"`
	Winner       string          `json:"winner"`       // "thief", "catcher", 或 ""
	TurnCount    int             `json:"turn_count"`
	AvailableMoves []int         `json:"available_moves"` // 当前可用的移动选项
	mu           sync.RWMutex
}

// 移动请求
type MoveRequest struct {
	TargetNodeID int `json:"target_node_id"`
}

// 移动响应
type MoveResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	GameState *GameState `json:"game_state,omitempty"`
}

// 创建第一关地图 - 4x4 网格（16个节点）
func CreateLevel1Map() GameMap {
	return GameMap{
		Nodes: []MapNode{
			// 第一行 (Y=0)
			{ID: 0, Position: Position{X: 0, Y: 0}, Edges: []int{1, 4}, IsEntry: true, IsExit: false},   // 入口（左上角）
			{ID: 1, Position: Position{X: 1, Y: 0}, Edges: []int{0, 2, 5}, IsEntry: false, IsExit: false},
			{ID: 2, Position: Position{X: 2, Y: 0}, Edges: []int{1, 3, 6}, IsEntry: false, IsExit: false},
			{ID: 3, Position: Position{X: 3, Y: 0}, Edges: []int{2, 7}, IsEntry: false, IsExit: false},
			
			// 第二行 (Y=1)
			{ID: 4, Position: Position{X: 0, Y: 1}, Edges: []int{0, 5, 8}, IsEntry: false, IsExit: false},
			{ID: 5, Position: Position{X: 1, Y: 1}, Edges: []int{1, 4, 6, 9}, IsEntry: false, IsExit: false},
			{ID: 6, Position: Position{X: 2, Y: 1}, Edges: []int{2, 5, 7, 10}, IsEntry: false, IsExit: false},
			{ID: 7, Position: Position{X: 3, Y: 1}, Edges: []int{3, 6, 11}, IsEntry: false, IsExit: false},
			
			// 第三行 (Y=2)
			{ID: 8, Position: Position{X: 0, Y: 2}, Edges: []int{4, 9, 12}, IsEntry: false, IsExit: false},
			{ID: 9, Position: Position{X: 1, Y: 2}, Edges: []int{5, 8, 10, 13}, IsEntry: false, IsExit: false},
			{ID: 10, Position: Position{X: 2, Y: 2}, Edges: []int{6, 9, 11, 14}, IsEntry: false, IsExit: false},
			{ID: 11, Position: Position{X: 3, Y: 2}, Edges: []int{7, 10, 15}, IsEntry: false, IsExit: false},
			
			// 第四行 (Y=3)
			{ID: 12, Position: Position{X: 0, Y: 3}, Edges: []int{8, 13}, IsEntry: false, IsExit: false},
			{ID: 13, Position: Position{X: 1, Y: 3}, Edges: []int{9, 12, 14}, IsEntry: false, IsExit: false},
			{ID: 14, Position: Position{X: 2, Y: 3}, Edges: []int{10, 13, 15}, IsEntry: false, IsExit: false},
			{ID: 15, Position: Position{X: 3, Y: 3}, Edges: []int{11, 14}, IsEntry: false, IsExit: true},  // 出口（右下角）
		},
	}
}

// 创建新游戏
func NewGame() *GameState {
	gameMap := CreateLevel1Map()
	
	// 找到入口和出口
	var entryID, exitID int
	for _, node := range gameMap.Nodes {
		if node.IsEntry {
			entryID = node.ID
		}
		if node.IsExit {
			exitID = node.ID
		}
	}
	
	game := &GameState{
		ID:          generateGameID(),
		Map:         gameMap,
		Thief:       GameCharacter{Role: RoleThief, NodeID: entryID, IsAlive: true},
		Catcher:     GameCharacter{Role: RoleCatcher, NodeID: exitID, IsAlive: true},
		CurrentTurn: RoleThief,
		IsOver:      false,
		Winner:      "",
		TurnCount:   0,
	}
	
	game.AvailableMoves = game.getAvailableMoves(RoleThief)
	
	return game
}

// 生成游戏ID
func generateGameID() string {
	return fmt.Sprintf("game_%d", time.Now().UnixNano())
}

// 获取可用移动
func (g *GameState) getAvailableMoves(role RoleType) []int {
	var currentNodeID int
	if role == RoleThief {
		currentNodeID = g.Thief.NodeID
	} else {
		currentNodeID = g.Catcher.NodeID
	}
	
	for _, node := range g.Map.Nodes {
		if node.ID == currentNodeID {
			return node.Edges
		}
	}
	
	return []int{}
}

// 执行移动
func (g *GameState) executeMove(role RoleType, targetNodeID int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	if g.IsOver {
		return fmt.Errorf("游戏已结束")
	}
	
	if g.CurrentTurn != role {
		return fmt.Errorf("不是%s的回合", role)
	}
	
	// 验证目标节点是否可达
	availableMoves := g.getAvailableMoves(role)
	validMove := false
	for _, move := range availableMoves {
		if move == targetNodeID {
			validMove = true
			break
		}
	}
	
	if !validMove {
		return fmt.Errorf("无效的移动目标")
	}
	
	// 执行移动
	if role == RoleThief {
		g.Thief.NodeID = targetNodeID
	} else {
		g.Catcher.NodeID = targetNodeID
	}
	
	// 检查胜负
	g.checkWinCondition()
	
	if !g.IsOver {
		// 切换回合
		if role == RoleThief {
			g.CurrentTurn = RoleCatcher
			g.AvailableMoves = g.getAvailableMoves(RoleCatcher)
		} else {
			g.CurrentTurn = RoleThief
			g.AvailableMoves = g.getAvailableMoves(RoleThief)
			g.TurnCount++
		}
	} else {
		g.AvailableMoves = []int{}
	}
	
	return nil
}

// 检查胜负条件
func (g *GameState) checkWinCondition() {
	// 检查小偷是否被抓住（无路可走）
	thiefMoves := g.getAvailableMoves(RoleThief)
	if len(thiefMoves) == 0 {
		g.IsOver = true
		g.Winner = "catcher"
		return
	}
	
	// 检查捕快是否抓住小偷（同一位置）
	if g.Thief.NodeID == g.Catcher.NodeID {
		g.IsOver = true
		g.Winner = "catcher"
		return
	}
	
	// 检查小偷是否到达出口（逃脱成功）
	for _, node := range g.Map.Nodes {
		if node.ID == g.Thief.NodeID && node.IsExit {
			g.IsOver = true
			g.Winner = "thief"
			return
		}
	}
}

// NPC AI - 简单决策树：向小偷方向移动
func (g *GameState) npcMove() int {
	catcherNode := g.getMapNode(g.Catcher.NodeID)
	thiefNode := g.getMapNode(g.Thief.NodeID)
	
	if catcherNode == nil || thiefNode == nil {
		// 随机移动
		return g.randomMove()
	}
	
	// 计算每个可能移动的距离，选择最接近小偷的
	bestMove := -1
	minDistance := float64(9999)
	
	for _, edgeID := range catcherNode.Edges {
		edgeNode := g.getMapNode(edgeID)
		if edgeNode != nil {
			distance := calculateDistance(edgeNode.Position, thiefNode.Position)
			if distance < minDistance {
				minDistance = distance
				bestMove = edgeID
			}
		}
	}
	
	if bestMove == -1 {
		return g.randomMove()
	}
	
	return bestMove
}

// 随机移动
func (g *GameState) randomMove() int {
	availableMoves := g.getAvailableMoves(RoleCatcher)
	if len(availableMoves) == 0 {
		return -1
	}
	rand.Seed(time.Now().UnixNano())
	return availableMoves[rand.Intn(len(availableMoves))]
}

// 获取地图节点
func (g *GameState) getMapNode(nodeID int) *MapNode {
	for i := range g.Map.Nodes {
		if g.Map.Nodes[i].ID == nodeID {
			return &g.Map.Nodes[i]
		}
	}
	return nil
}

// 计算两点距离
func calculateDistance(p1, p2 Position) float64 {
	dx := float64(p1.X - p2.X)
	dy := float64(p1.Y - p2.Y)
	return dx*dx + dy*dy
}

// 游戏管理器
type GameManager struct {
	games map[string]*GameState
	mu    sync.RWMutex
}

func NewGameManager() *GameManager {
	return &GameManager{
		games: make(map[string]*GameState),
	}
}

// 创建新游戏
func (gm *GameManager) CreateGame() *GameState {
	gm.mu.Lock()
	defer gm.mu.Unlock()
	
	game := NewGame()
	gm.games[game.ID] = game
	return game
}

// 获取游戏
func (gm *GameManager) GetGame(gameID string) (*GameState, bool) {
	gm.mu.RLock()
	defer gm.mu.RUnlock()
	
	game, exists := gm.games[gameID]
	return game, exists
}

var gameManager = NewGameManager()

// HTTP Handlers
func handleCreateGame(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	game := gameManager.CreateGame()
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(game)
}

func handleGetGame(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	gameID := r.URL.Query().Get("id")
	if gameID == "" {
		http.Error(w, "Missing game id", http.StatusBadRequest)
		return
	}
	
	game, exists := gameManager.GetGame(gameID)
	if !exists {
		http.Error(w, "Game not found", http.StatusNotFound)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(game)
}

func handlePlayerMove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	gameID := r.URL.Query().Get("id")
	if gameID == "" {
		http.Error(w, "Missing game id", http.StatusBadRequest)
		return
	}
	
	var req MoveRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	
	game, exists := gameManager.GetGame(gameID)
	if !exists {
		http.Error(w, "Game not found", http.StatusNotFound)
		return
	}
	
	// 执行玩家移动
	err = game.executeMove(RoleThief, req.TargetNodeID)
	if err != nil {
		response := MoveResponse{
			Success: false,
			Message: err.Error(),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}
	
	// 如果游戏未结束，执行NPC移动
	if !game.IsOver {
		npcTarget := game.npcMove()
		if npcTarget != -1 {
			game.executeMove(RoleCatcher, npcTarget)
		}
	}
	
	response := MoveResponse{
		Success:   true,
		Message:   "Move executed",
		GameState: game,
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/api/game/create", handleCreateGame)
	http.HandleFunc("/api/game/get", handleGetGame)
	http.HandleFunc("/api/game/move", handlePlayerMove)
	
	port := ":8080"
	fmt.Printf("Server starting on port %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
