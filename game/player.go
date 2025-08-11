package game

// Player プレイヤーの構造体
type Player struct {
	name  string
	cards []*Card
}

// NewPlayer 新しいプレイヤーを作成
func NewPlayer(name string) *Player {
	return &Player{
		name:  name,
		cards: make([]*Card, 0),
	}
}

// AddCard カードを追加
func (p *Player) AddCard(card *Card) {
	if card != nil {
		p.cards = append(p.cards, card)
	}
}

// GetCards 手札を取得
func (p *Player) GetCards() []*Card {
	return p.cards
}

// GetScore スコアを計算
func (p *Player) GetScore() int {
	score := 0
	aces := 0

	// まずエース以外のカードを計算
	for _, card := range p.cards {
		if card.Rank == Ace {
			aces++
		} else {
			score += card.Value()
		}
	}

	// エースを処理（11として扱い、必要に応じて1に調整）
	for i := 0; i < aces; i++ {
		if score+11 <= 21 {
			score += 11
		} else {
			score += 1
		}
	}

	return score
}

// ShowCards 手札を表示用の文字列で取得
func (p *Player) ShowCards() string {
	if len(p.cards) == 0 {
		return "なし"
	}

	result := ""
	for i, card := range p.cards {
		if i > 0 {
			result += " "
		}
		result += card.String()
	}
	return result
}

// ShowHiddenCards 隠れたカードを含む手札を表示（ディーラー用）
func (p *Player) ShowHiddenCards() string {
	if len(p.cards) == 0 {
		return "なし"
	}

	result := ""
	for i, card := range p.cards {
		if i > 0 {
			result += " "
		}
		if i == 1 { // 2枚目のカードを隠す
			result += "??"
		} else {
			result += card.String()
		}
	}
	return result
}

// Reset プレイヤーをリセット
func (p *Player) Reset() {
	p.cards = make([]*Card, 0)
}

// GetName プレイヤー名を取得
func (p *Player) GetName() string {
	return p.name
}

// HasBlackJack ブラックジャックかどうかを判定
func (p *Player) HasBlackJack() bool {
	return len(p.cards) == 2 && p.GetScore() == 21
}

// IsBust バストかどうかを判定
func (p *Player) IsBust() bool {
	return p.GetScore() > 21
}
