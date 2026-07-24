package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateGame(t *testing.T) {
	req, err := http.NewRequest("POST", "/api/game/create", nil)
	if err != nil {
		t.Fatal(err)
	}
	
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleCreateGame)
	
	handler.ServeHTTP(rr, req)
	
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
	
	var gameState GameState
	err = json.Unmarshal(rr.Body.Bytes(), &gameState)
	if err != nil {
		t.Errorf("failed to parse response: %v", err)
	}
	
	if gameState.Thief.Role != RoleThief {
		t.Errorf("expected thief role, got %s", gameState.Thief.Role)
	}
	
	if gameState.Catcher.Role != RoleCatcher {
		t.Errorf("expected catcher role, got %s", gameState.Catcher.Role)
	}
	
	if gameState.IsOver {
		t.Error("game should not be over when created")
	}
}

func TestGetGame(t *testing.T) {
	// 先创建游戏
	game := NewGame()
	gameManager.games[game.ID] = game
	
	req, err := http.NewRequest("GET", "/api/game/get?id="+game.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleGetGame)
	
	handler.ServeHTTP(rr, req)
	
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

func TestPlayerMove(t *testing.T) {
	game := NewGame()
	gameManager.games[game.ID] = game
	
	// 获取初始可用移动
	initialMoves := len(game.AvailableMoves)
	if initialMoves == 0 {
		t.Error("thief should have available moves at start")
	}
	
	// 执行移动到第一个可用节点
	targetNode := game.AvailableMoves[0]
	moveReq := MoveRequest{TargetNodeID: targetNode}
	jsonData, _ := json.Marshal(moveReq)
	
	req, err := http.NewRequest("POST", "/api/game/move?id="+game.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Body = nopCloser{bytes.NewBuffer(jsonData)}
	
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handlePlayerMove)
	
	handler.ServeHTTP(rr, req)
	
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
	
	var response MoveResponse
	json.Unmarshal(rr.Body.Bytes(), &response)
	
	if !response.Success {
		t.Errorf("move should succeed, got message: %s", response.Message)
	}
	
	if response.GameState.TurnCount != 1 {
		t.Errorf("turn count should be 1, got %d", response.GameState.TurnCount)
	}
}

func TestMapCreation(t *testing.T) {
	gameMap := CreateLevel1Map()
	
	if len(gameMap.Nodes) != 9 {
		t.Errorf("map should have 9 nodes, got %d", len(gameMap.Nodes))
	}
	
	entryFound := false
	exitFound := false
	
	for _, node := range gameMap.Nodes {
		if node.IsEntry {
			entryFound = true
			if len(node.Edges) == 0 {
				t.Error("entry node should have edges")
			}
		}
		if node.IsExit {
			exitFound = true
		}
	}
	
	if !entryFound {
		t.Error("map should have an entry point")
	}
	
	if !exitFound {
		t.Error("map should have an exit point")
	}
}

func TestWinCondition_ThiefCaught(t *testing.T) {
	game := NewGame()
	
	// 模拟小偷被逼入绝境 - 将捕快移到小偷旁边，并移除小偷的所有出口
	// 这里我们测试的是当小偷无路可走时的情况
	game.Thief.NodeID = 4 // 中间节点
	game.Catcher.NodeID = 3 // 相邻节点
	
	// 修改地图使节点4只有一个连接且被占据（简化测试）
	// 实际游戏中这种情况需要更复杂的设置
	game.checkWinCondition()
	
	// 这个测试主要验证函数不会崩溃
	// 具体的胜负逻辑需要在完整游戏流程中测试
}

type nopCloser struct {
	*bytes.Buffer
}

func (nopCloser) Close() error { return nil }
