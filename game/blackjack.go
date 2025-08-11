package game

import (
	"fmt"
)

// BlackJack ゲームの構造体
type BlackJack struct {
	deck     *Deck
	player   *Player
	dealer   *Player
	gameOver bool
}

// NewBlackJack 新しいBlackJackゲームを作成
func NewBlackJack() *BlackJack {
	return &BlackJack{
		deck:     NewDeck(),
		player:   NewPlayer("プレイヤー"),
		dealer:   NewPlayer("ディーラー"),
		gameOver: false,
	}
}

// Play ゲームを開始
func (bj *BlackJack) Play() {
	bj.resetGame()

	fmt.Println("\n🎮 新しいゲームを開始します！")
	fmt.Println("================================")

	// 初期カードを配る
	bj.dealInitialCards()

	// プレイヤーのターン
	bj.playerTurn()

	// ゲームが続いている場合、ディーラーのターン
	if !bj.gameOver {
		bj.dealerTurn()
	}

	// 結果を表示
	bj.showResult()
}

// resetGame ゲームをリセット
func (bj *BlackJack) resetGame() {
	bj.deck = NewDeck()
	bj.player.Reset()
	bj.dealer.Reset()
	bj.gameOver = false
}

// dealInitialCards 初期カードを配る
func (bj *BlackJack) dealInitialCards() {
	// プレイヤーに2枚配る
	bj.player.AddCard(bj.deck.DrawCard())
	bj.player.AddCard(bj.deck.DrawCard())

	// ディーラーに2枚配る（1枚は隠す）
	bj.dealer.AddCard(bj.deck.DrawCard())
	bj.dealer.AddCard(bj.deck.DrawCard())

	// 現在の状況を表示
	bj.showCurrentState()
}

// playerTurn プレイヤーのターン
func (bj *BlackJack) playerTurn() {
	fmt.Println("\n👤 プレイヤーのターン")
	fmt.Println("==================")

	for {
		fmt.Printf("現在の手札: %s (合計: %d)\n", bj.player.ShowCards(), bj.player.GetScore())

		if bj.player.GetScore() >= 21 {
			if bj.player.GetScore() > 21 {
				fmt.Println("💥 バスト！21を超えました。")
				bj.gameOver = true
			}
			break
		}

		fmt.Print("カードを引きますか？ (y/n): ")
		var choice string
		fmt.Scanln(&choice)

		if choice == "y" || choice == "Y" {
			card := bj.deck.DrawCard()
			bj.player.AddCard(card)
			fmt.Printf("引いたカード: %s\n", card.String())
		} else {
			break
		}
	}
}

// dealerTurn ディーラーのターン
func (bj *BlackJack) dealerTurn() {
	fmt.Println("\n🎭 ディーラーのターン")
	fmt.Println("==================")
	fmt.Printf("ディーラーの手札: %s (合計: %d)\n", bj.dealer.ShowCards(), bj.dealer.GetScore())

	// ディーラーは17以上になるまでカードを引く
	for bj.dealer.GetScore() < 17 {
		card := bj.deck.DrawCard()
		bj.dealer.AddCard(card)
		fmt.Printf("ディーラーが引いたカード: %s\n", card.String())
		fmt.Printf("ディーラーの手札: %s (合計: %d)\n", bj.dealer.ShowCards(), bj.dealer.GetScore())

		if bj.dealer.GetScore() > 21 {
			fmt.Println("💥 ディーラーがバストしました！")
			bj.gameOver = true
			break
		}
	}
}

// showCurrentState 現在の状況を表示
func (bj *BlackJack) showCurrentState() {
	fmt.Printf("プレイヤーの手札: %s (合計: %d)\n", bj.player.ShowCards(), bj.player.GetScore())
	fmt.Printf("ディーラーの手札: %s (合計: %d)\n", bj.dealer.ShowHiddenCards(), bj.dealer.GetScore()-bj.dealer.GetCards()[1].Value())
}

// showResult 結果を表示
func (bj *BlackJack) showResult() {
	fmt.Println("\n🏁 ゲーム結果")
	fmt.Println("============")
	fmt.Printf("プレイヤー: %s (合計: %d)\n", bj.player.ShowCards(), bj.player.GetScore())
	fmt.Printf("ディーラー: %s (合計: %d)\n", bj.dealer.ShowCards(), bj.dealer.GetScore())

	winner := bj.determineWinner()
	switch winner {
	case "player":
		fmt.Println("🎉 プレイヤーの勝利！")
	case "dealer":
		fmt.Println("😔 ディーラーの勝利...")
	case "tie":
		fmt.Println("🤝 引き分け！")
	}
}

// determineWinner 勝者を決定
func (bj *BlackJack) determineWinner() string {
	playerScore := bj.player.GetScore()
	dealerScore := bj.dealer.GetScore()

	// バストの判定（新しい関数を使用）
	if IsBust(playerScore) {
		return "dealer"
	}
	if IsBust(dealerScore) {
		return "player"
	}

	// スコアの比較
	if playerScore > dealerScore {
		return "player"
	} else if dealerScore > playerScore {
		return "dealer"
	} else {
		return "tie"
	}
}
