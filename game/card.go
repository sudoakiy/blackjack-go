package game

import "fmt"

// Suit スート（マーク）の型
type Suit int

const (
	Spades Suit = iota
	Hearts
	Diamonds
	Clubs
)

// Rank ランク（数字）の型
type Rank int

const (
	Ace Rank = iota + 1
	Two
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	Ten
	Jack
	Queen
	King
)

// Card カードの構造体
type Card struct {
	Suit Suit
	Rank Rank
}

// NewCard 新しいカードを作成
func NewCard(suit Suit, rank Rank) *Card {
	return &Card{
		Suit: suit,
		Rank: rank,
	}
}

// String カードの文字列表現
func (c *Card) String() string {
	return fmt.Sprintf("%s%s", c.RankString(), c.SuitString())
}

// SuitString スートの文字列表現
func (c *Card) SuitString() string {
	switch c.Suit {
	case Spades:
		return "♠"
	case Hearts:
		return "♥"
	case Diamonds:
		return "♦"
	case Clubs:
		return "♣"
	default:
		return "?"
	}
}

// RankString ランクの文字列表現
func (c *Card) RankString() string {
	switch c.Rank {
	case Ace:
		return "A"
	case Jack:
		return "J"
	case Queen:
		return "Q"
	case King:
		return "K"
	default:
		return fmt.Sprintf("%d", c.Rank)
	}
}

// Value カードの値を取得（BlackJack用）
func (c *Card) Value() int {
	switch c.Rank {
	case Ace:
		return 11 // エースは11として扱う（必要に応じて1に調整）
	case Jack, Queen, King:
		return 10
	default:
		return int(c.Rank)
	}
}
