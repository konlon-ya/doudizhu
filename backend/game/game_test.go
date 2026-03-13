package game

import (
	"testing"
)

// 测试创建一副牌
func TestNewDeck(t *testing.T) {
	deck := NewDeck()
	
	// 检查牌的数量
	if len(deck) != 54 {
		t.Errorf("期望54张牌，实际得到 %d 张", len(deck))
	}
}

// 测试单张牌型
func TestAnalyzeHandSingle(t *testing.T) {
	cards := []Card{{Suit: Heart, Rank: Rank5}}
	hand := AnalyzeHand(cards)
	
	if hand.Type != Single {
		t.Errorf("期望牌型为单张，实际得到 %v", hand.Type)
	}
}

// 测试对子牌型
func TestAnalyzeHandPair(t *testing.T) {
	cards := []Card{
		{Suit: Heart, Rank: Rank5},
		{Suit: Diamond, Rank: Rank5},
	}
	hand := AnalyzeHand(cards)
	
	if hand.Type != Pair {
		t.Errorf("期望牌型为对子，实际得到 %v", hand.Type)
	}
}

// 测试三张牌型
func TestAnalyzeHandTriple(t *testing.T) {
	cards := []Card{
		{Suit: Heart, Rank: Rank5},
		{Suit: Diamond, Rank: Rank5},
		{Suit: Club, Rank: Rank5},
	}
	hand := AnalyzeHand(cards)
	
	if hand.Type != Triple {
		t.Errorf("期望牌型为三张，实际得到 %v", hand.Type)
	}
}

// 测试炸弹牌型
func TestAnalyzeHandBomb(t *testing.T) {
	cards := []Card{
		{Suit: Heart, Rank: Rank5},
		{Suit: Diamond, Rank: Rank5},
		{Suit: Club, Rank: Rank5},
		{Suit: Spade, Rank: Rank5},
	}
	hand := AnalyzeHand(cards)
	
	if hand.Type != Bomb {
		t.Errorf("期望牌型为炸弹，实际得到 %v", hand.Type)
	}
}

// 测试王炸
func TestAnalyzeHandJokerBomb(t *testing.T) {
	cards := []Card{
		{Suit: Joker, Rank: RankJokerS},
		{Suit: Joker, Rank: RankJokerB},
	}
	hand := AnalyzeHand(cards)
	
	if hand.Type != JokerBomb {
		t.Errorf("期望牌型为王炸，实际得到 %v", hand.Type)
	}
}

// 测试牌型比较
func TestCanBeat(t *testing.T) {
	// 大单张压小单张
	hand1 := Hand{Type: Single, Value: 10}
	hand2 := Hand{Type: Single, Value: 5}
	
	if !CanBeat(hand1, hand2) {
		t.Error("大单张应该能压过小单张")
	}
	
	// 炸弹压三张
	hand3 := Hand{Type: Bomb, Value: 5}
	hand4 := Hand{Type: Triple, Value: 10}
	
	if !CanBeat(hand3, hand4) {
		t.Error("炸弹应该能压过三张")
	}
	
	// 王炸最大
	hand5 := Hand{Type: JokerBomb, Value: 1000}
	hand6 := Hand{Type: Bomb, Value: 15}
	
	if !CanBeat(hand5, hand6) {
		t.Error("王炸应该能压过炸弹")
	}
}
