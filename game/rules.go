package game

// IsBlackJack ブラックジャックかどうかを判定
func IsBlackJack(score int) bool {
	return score == 21
}

// IsBust バストかどうかを判定
func IsBust(score int) bool {
	return score > 21
}

// GetDealerMinScore ディーラーの最小スコアを取得
func GetDealerMinScore() int {
	return 17
}
