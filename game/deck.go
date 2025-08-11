package game

import (
	"math/rand"
	"time"
)

// Deck デッキの構造体
type Deck struct {
	cards []*Card
}

// NewDeck 新しいデッキを作成
func NewDeck() *Deck {
	deck := &Deck{
		cards: make([]*Card, 0, 52),
	}

	// 52枚のカードを作成
	for suit := Spades; suit <= Clubs; suit++ {
		for rank := Ace; rank <= King; rank++ {
			deck.cards = append(deck.cards, NewCard(suit, rank))
		}
	}

	// デッキをシャッフル
	deck.Shuffle()

	return deck
}

// Shuffle デッキをシャッフル
func (d *Deck) Shuffle() {
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(d.cards), func(i, j int) {
		d.cards[i], d.cards[j] = d.cards[j], d.cards[i]
	})
}

// DrawCard カードを1枚引く
func (d *Deck) DrawCard() *Card {
	if len(d.cards) == 0 {
		return nil
	}

	card := d.cards[len(d.cards)-1]
	d.cards = d.cards[:len(d.cards)-1]
	return card
}

// RemainingCards 残りのカード枚数を取得
func (d *Deck) RemainingCards() int {
	return len(d.cards)
}

// IsEmpty デッキが空かどうかを確認
func (d *Deck) IsEmpty() bool {
	return len(d.cards) == 0
}
