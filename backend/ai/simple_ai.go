package ai

import (
	"doudizhu/backend/game"
	"math/rand"
)

// SimpleAI 简单的AI玩家
type SimpleAI struct {
	Player *game.Player
}

// NewSimpleAI 创建一个简单AI
func NewSimpleAI(player *game.Player) *SimpleAI {
	return &SimpleAI{
		Player: player,
	}
}

// DecidePlay AI决定出什么牌
// 这是一个非常简化的AI逻辑，实际游戏中需要更复杂的策略
func (ai *SimpleAI) DecidePlay(lastPlay []game.Card) []game.Card {
	// 如果是第一次出牌（没有上家的牌），出最小的单张
	if len(lastPlay) == 0 {
		return ai.playSmallestSingle()
	}

	// 分析上家的牌型
	lastHand := game.AnalyzeHand(lastPlay)

	// 尝试找到能压过上家的牌
	switch lastHand.Type {
	case game.Single:
		return ai.findBiggerSingle(lastPlay[0])
	case game.Pair:
		return ai.findBiggerPair(lastPlay[0])
	case game.Triple:
		return ai.findBiggerTriple(lastPlay[0])
	default:
		// 其他牌型暂时不处理，选择过牌
		return nil
	}
}

// playSmallestSingle 出最小的单张
func (ai *SimpleAI) playSmallestSingle() []game.Card {
	if len(ai.Player.Cards) == 0 {
		return nil
	}

	// 找到最小的牌
	smallest := ai.Player.Cards[0]
	for _, card := range ai.Player.Cards {
		if card.Rank < smallest.Rank {
			smallest = card
		}
	}

	return []game.Card{smallest}
}

// findBiggerSingle 找到比指定牌大的单张
func (ai *SimpleAI) findBiggerSingle(card game.Card) []game.Card {
	for _, c := range ai.Player.Cards {
		if c.Rank > card.Rank {
			return []game.Card{c}
		}
	}
	return nil // 没有更大的牌，选择过
}

// findBiggerPair 找到比指定对子大的对子
func (ai *SimpleAI) findBiggerPair(card game.Card) []game.Card {
	// 统计每个点数的数量
	rankCount := make(map[game.Rank][]game.Card)
	for _, c := range ai.Player.Cards {
		rankCount[c.Rank] = append(rankCount[c.Rank], c)
	}

	// 找到比指定牌大的对子
	for rank, cards := range rankCount {
		if len(cards) >= 2 && rank > card.Rank {
			return cards[:2]
		}
	}

	return nil
}

// findBiggerTriple 找到比指定三张大的三张
func (ai *SimpleAI) findBiggerTriple(card game.Card) []game.Card {
	// 统计每个点数的数量
	rankCount := make(map[game.Rank][]game.Card)
	for _, c := range ai.Player.Cards {
		rankCount[c.Rank] = append(rankCount[c.Rank], c)
	}

	// 找到比指定牌大的三张
	for rank, cards := range rankCount {
		if len(cards) >= 3 && rank > card.Rank {
			return cards[:3]
		}
	}

	return nil
}

// ShouldPass AI决定是否过牌
func (ai *SimpleAI) ShouldPass(lastPlay []game.Card) bool {
	// 如果找不到能出的牌，就过
	cards := ai.DecidePlay(lastPlay)
	return len(cards) == 0
}

// RandomPlay 随机出牌（用于测试）
func (ai *SimpleAI) RandomPlay() []game.Card {
	if len(ai.Player.Cards) == 0 {
		return nil
	}

	// 随机选择1-3张牌
	count := rand.Intn(3) + 1
	if count > len(ai.Player.Cards) {
		count = len(ai.Player.Cards)
	}

	return ai.Player.Cards[:count]
}
