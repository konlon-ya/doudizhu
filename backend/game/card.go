package game

import "fmt"

// 花色枚举
type Suit int

const (
	Diamond Suit = iota // 方块
	Club                // 梅花
	Heart               // 红桃
	Spade               // 黑桃
	Joker               // 王（小王和大王）
)

// 点数枚举（3最小，大王最大）
type Rank int

const (
	Rank3 Rank = iota + 3
	Rank4
	Rank5
	Rank6
	Rank7
	Rank8
	Rank9
	Rank10
	RankJ
	RankQ
	RankK
	RankA
	Rank2      // 2是大牌
	RankJokerS // 小王
	RankJokerB // 大王
)

// Card 表示一张牌
type Card struct {
	Suit Suit // 花色
	Rank Rank // 点数
}

// String 返回卡牌的字符串表示
func (c Card) String() string {
	rankStr := map[Rank]string{
		Rank3: "3", Rank4: "4", Rank5: "5", Rank6: "6", Rank7: "7",
		Rank8: "8", Rank9: "9", Rank10: "10", RankJ: "J", RankQ: "Q",
		RankK: "K", RankA: "A", Rank2: "2", RankJokerS: "小王", RankJokerB: "大王",
	}
	suitStr := map[Suit]string{
		Diamond: "♦", Club: "♣", Heart: "♥", Spade: "♠", Joker: "",
	}
	return fmt.Sprintf("%s%s", suitStr[c.Suit], rankStr[c.Rank])
}

// NewDeck 创建一副完整的54张牌
func NewDeck() []Card {
	deck := make([]Card, 0, 54)

	// 生成52张普通牌（4种花色 × 13张）
	for suit := Diamond; suit <= Spade; suit++ {
		for rank := Rank3; rank <= Rank2; rank++ {
			deck = append(deck, Card{Suit: suit, Rank: rank})
		}
	}

	// 添加两张王
	deck = append(deck, Card{Suit: Joker, Rank: RankJokerS}) // 小王
	deck = append(deck, Card{Suit: Joker, Rank: RankJokerB}) // 大王

	return deck
}
