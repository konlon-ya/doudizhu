package game

import "sort"

// HandType 牌型枚举
type HandType int

const (
	Invalid     HandType = iota // 无效牌型
	Single                      // 单张
	Pair                        // 对子
	Triple                      // 三张
	TripleOne                   // 三带一
	TriplePair                  // 三带二
	Straight                    // 顺子（至少5张）
	PairStraight                // 连对（至少3对）
	TripleStraight              // 飞机（至少2个三张）
	Bomb                        // 炸弹（4张相同）
	JokerBomb                   // 王炸（双王）
)

// Hand 表示一手牌
type Hand struct {
	Cards []Card
	Type  HandType
	Value int // 用于比较大小的值
}

// AnalyzeHand 分析牌型
func AnalyzeHand(cards []Card) Hand {
	if len(cards) == 0 {
		return Hand{Type: Invalid}
	}

	// 按点数排序
	sortedCards := make([]Card, len(cards))
	copy(sortedCards, cards)
	sort.Slice(sortedCards, func(i, j int) bool {
		return sortedCards[i].Rank < sortedCards[j].Rank
	})

	// 统计每个点数的数量
	rankCount := make(map[Rank]int)
	for _, card := range sortedCards {
		rankCount[card.Rank]++
	}

	hand := Hand{Cards: sortedCards}

	// 判断牌型
	switch len(cards) {
	case 1:
		hand.Type = Single
		hand.Value = int(sortedCards[0].Rank)

	case 2:
		if sortedCards[0].Rank == sortedCards[1].Rank {
			// 对子
			hand.Type = Pair
			hand.Value = int(sortedCards[0].Rank)
		} else if sortedCards[0].Rank == RankJokerS && sortedCards[1].Rank == RankJokerB {
			// 王炸
			hand.Type = JokerBomb
			hand.Value = 1000 // 王炸最大
		} else {
			hand.Type = Invalid
		}

	case 3:
		if sortedCards[0].Rank == sortedCards[1].Rank && sortedCards[1].Rank == sortedCards[2].Rank {
			// 三张
			hand.Type = Triple
			hand.Value = int(sortedCards[0].Rank)
		} else {
			hand.Type = Invalid
		}

	case 4:
		if sortedCards[0].Rank == sortedCards[1].Rank &&
			sortedCards[1].Rank == sortedCards[2].Rank &&
			sortedCards[2].Rank == sortedCards[3].Rank {
			// 炸弹
			hand.Type = Bomb
			hand.Value = int(sortedCards[0].Rank)
		} else if len(rankCount) == 2 {
			// 可能是三带一
			for rank, count := range rankCount {
				if count == 3 {
					hand.Type = TripleOne
					hand.Value = int(rank)
					break
				}
			}
		} else {
			hand.Type = Invalid
		}

	case 5:
		if len(rankCount) == 2 {
			// 可能是三带二
			for rank, count := range rankCount {
				if count == 3 {
					hand.Type = TriplePair
					hand.Value = int(rank)
					break
				}
			}
		} else if isStraight(sortedCards) {
			// 顺子
			hand.Type = Straight
			hand.Value = int(sortedCards[len(sortedCards)-1].Rank)
		} else {
			hand.Type = Invalid
		}

	default:
		// 更长的牌型：顺子、连对、飞机等
		if isStraight(sortedCards) {
			hand.Type = Straight
			hand.Value = int(sortedCards[len(sortedCards)-1].Rank)
		} else if isPairStraight(sortedCards) {
			hand.Type = PairStraight
			hand.Value = int(sortedCards[len(sortedCards)-1].Rank)
		} else {
			hand.Type = Invalid
		}
	}

	return hand
}

// isStraight 判断是否是顺子（至少5张连续的牌）
func isStraight(cards []Card) bool {
	if len(cards) < 5 {
		return false
	}

	// 2和王不能在顺子中
	for _, card := range cards {
		if card.Rank >= Rank2 {
			return false
		}
	}

	// 检查是否连续
	for i := 1; i < len(cards); i++ {
		if cards[i].Rank != cards[i-1].Rank+1 {
			return false
		}
	}

	return true
}

// isPairStraight 判断是否是连对（至少3对连续的对子）
func isPairStraight(cards []Card) bool {
	if len(cards) < 6 || len(cards)%2 != 0 {
		return false
	}

	// 检查每两张是否是对子
	for i := 0; i < len(cards); i += 2 {
		if cards[i].Rank != cards[i+1].Rank {
			return false
		}
	}

	// 检查对子是否连续
	for i := 2; i < len(cards); i += 2 {
		if cards[i].Rank != cards[i-2].Rank+1 {
			return false
		}
	}

	return true
}

// CanBeat 判断hand1是否能压过hand2
func CanBeat(hand1, hand2 Hand) bool {
	// 王炸最大
	if hand1.Type == JokerBomb {
		return true
	}
	if hand2.Type == JokerBomb {
		return false
	}

	// 炸弹可以压其他牌型
	if hand1.Type == Bomb && hand2.Type != Bomb {
		return true
	}
	if hand2.Type == Bomb && hand1.Type != Bomb {
		return false
	}

	// 相同牌型才能比较
	if hand1.Type != hand2.Type {
		return false
	}

	// 相同牌型比较大小
	return hand1.Value > hand2.Value
}
