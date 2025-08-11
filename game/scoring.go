package game

// CalculateCardValue カードの値を計算
func CalculateCardValue(rank Rank) int {
	switch rank {
	case Ace:
		return 11 // 後で調整される
	case Jack, Queen, King:
		return 10
	default:
		return int(rank)
	}
}

// AdjustAceValue エースの値を調整（1または11）
func AdjustAceValue(currentScore, aceCount int) int {
	score := currentScore
	for i := 0; i < aceCount; i++ {
		if score+11 <= 21 {
			score += 11
		} else {
			score += 1
		}
	}
	return score
}
