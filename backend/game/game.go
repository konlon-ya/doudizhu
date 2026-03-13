package game

import (
	"fmt"
	"log"
	"math/rand"
	"time"
)

// Player 表示一个玩家
type Player struct {
	ID    string  // 玩家ID
	Name  string  // 玩家名称
	Cards []Card  // 手牌
	IsAI  bool    // 是否是AI玩家
}

// Game 表示一局游戏
type Game struct {
	ID           string    // 游戏ID
	Players      []*Player // 3个玩家
	LandlordCard []Card    // 地主牌（3张底牌）
	LandlordIdx  int       // 地主索引（-1表示还未确定）
	CurrentTurn  int       // 当前回合玩家索引
	LastPlay     []Card    // 上一次出的牌
	LastPlayer   int       // 上一次出牌的玩家索引
	Status       string    // 游戏状态：waiting, playing, finished
}

// NewGame 创建一个新游戏
func NewGame(gameID string) *Game {
	return &Game{
		ID:          gameID,
		Players:     make([]*Player, 0, 3),
		LandlordIdx: -1,
		Status:      "waiting",
	}
}

// AddPlayer 添加玩家到游戏
func (g *Game) AddPlayer(player *Player) bool {
	if len(g.Players) >= 3 {
		return false
	}
	g.Players = append(g.Players, player)
	return true
}

// Start 开始游戏（发牌）
func (g *Game) Start() {
	if len(g.Players) != 3 {
		return
	}

	// 创建并洗牌
	deck := NewDeck()
	g.shuffleDeck(deck)

	// 发牌：每人17张，留3张作为地主牌
	for i := 0; i < 51; i++ {
		playerIdx := i % 3
		g.Players[playerIdx].Cards = append(g.Players[playerIdx].Cards, deck[i])
	}

	// 最后3张作为地主牌
	g.LandlordCard = deck[51:]

	// 游戏状态改为进行中
	g.Status = "playing"

	// 随机选择一个玩家开始叫地主（简化版，直接随机分配地主）
	g.LandlordIdx = rand.Intn(3)
	
	// 地主获得3张底牌
	g.Players[g.LandlordIdx].Cards = append(g.Players[g.LandlordIdx].Cards, g.LandlordCard...)
	
	// 地主先出牌
	g.CurrentTurn = g.LandlordIdx
}

// shuffleDeck 洗牌
func (g *Game) shuffleDeck(deck []Card) {
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(deck), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})
}

// PlayCards 玩家出牌
func (g *Game) PlayCards(playerIdx int, cards []Card) bool {
	// 检查是否轮到该玩家
	if playerIdx != g.CurrentTurn {
		log.Printf("不是该玩家回合: 当前回合=%d, 玩家=%d", g.CurrentTurn, playerIdx)
		return false
	}

	// 检查玩家是否有这些牌
	if !g.hasCards(playerIdx, cards) {
		log.Printf("玩家没有这些牌")
		return false
	}

	// 验证牌型
	currentHand := AnalyzeHand(cards)
	if currentHand.Type == Invalid {
		log.Printf("无效牌型")
		return false
	}

	// 如果不是第一次出牌且不是自己上次出的牌，需要验证是否能压过上家
	if g.LastPlay != nil && len(g.LastPlay) > 0 && g.LastPlayer != playerIdx {
		lastHand := AnalyzeHand(g.LastPlay)
		
		if !CanBeat(currentHand, lastHand) {
			log.Printf("牌型无法压过上家")
			return false
		}
	}

	// 从玩家手牌中移除出的牌
	g.removeCardsFromPlayer(playerIdx, cards)

	// 更新游戏状态
	g.LastPlay = cards
	g.LastPlayer = playerIdx

	// 检查玩家是否赢了（手牌为空）
	if len(g.Players[playerIdx].Cards) == 0 {
		g.Status = "finished"
		log.Printf("玩家 %d 获胜！", playerIdx)
		return true
	}

	// 轮到下一个玩家
	g.CurrentTurn = (g.CurrentTurn + 1) % 3

	return true
}

// hasCards 检查玩家是否拥有指定的牌
func (g *Game) hasCards(playerIdx int, cards []Card) bool {
	player := g.Players[playerIdx]
	cardCount := make(map[string]int)
	
	// 统计玩家手牌
	for _, card := range player.Cards {
		key := fmt.Sprintf("%d-%d", card.Suit, card.Rank)
		cardCount[key]++
	}
	
	// 检查要出的牌
	for _, card := range cards {
		key := fmt.Sprintf("%d-%d", card.Suit, card.Rank)
		if cardCount[key] <= 0 {
			return false
		}
		cardCount[key]--
	}
	
	return true
}

// Pass 玩家选择不出（过）
func (g *Game) Pass(playerIdx int) bool {
	if playerIdx != g.CurrentTurn {
		return false
	}

	// 如果是自己上次出的牌，不能过
	if g.LastPlayer == playerIdx {
		return false
	}

	// 轮到下一个玩家
	g.CurrentTurn = (g.CurrentTurn + 1) % 3

	// 如果回到上次出牌的玩家，清空LastPlay（新一轮）
	if g.CurrentTurn == g.LastPlayer {
		g.LastPlay = nil
	}

	return true
}

// removeCardsFromPlayer 从玩家手牌中移除指定的牌
func (g *Game) removeCardsFromPlayer(playerIdx int, cards []Card) {
	player := g.Players[playerIdx]
	newCards := make([]Card, 0, len(player.Cards))
	
	// 创建要移除的牌的映射
	toRemove := make(map[string]bool)
	for _, card := range cards {
		key := fmt.Sprintf("%d-%d", card.Suit, card.Rank)
		toRemove[key] = true
	}
	
	// 保留不在移除列表中的牌
	for _, card := range player.Cards {
		key := fmt.Sprintf("%d-%d", card.Suit, card.Rank)
		if !toRemove[key] {
			newCards = append(newCards, card)
		} else {
			delete(toRemove, key) // 只移除一次
		}
	}
	
	// 直接修改游戏中的玩家手牌
	g.Players[playerIdx].Cards = newCards
	log.Printf("移除后玩家 %d 手牌: %v", playerIdx, g.Players[playerIdx].Cards)
}
