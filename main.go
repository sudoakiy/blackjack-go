package main

import (
	"fmt"
	"os"

	"blackjack-go/game"
)

func main() {
	fmt.Println("🎰 BlackJack ゲームへようこそ！")
	fmt.Println("==================================")

	// ゲームの初期化
	blackjack := game.NewBlackJack()

	// ゲーム開始
	for {
		fmt.Println("\n1. ゲーム開始")
		fmt.Println("2. ルール説明")
		fmt.Println("3. 終了")
		fmt.Print("選択してください (1-3): ")

		var choice string
		fmt.Scanln(&choice)

		switch choice {
		case "1":
			blackjack.Play()
		case "2":
			showRules()
		case "3":
			fmt.Println("ゲームを終了します。お疲れ様でした！")
			os.Exit(0)
		default:
			fmt.Println("無効な選択です。1-3の数字を入力してください。")
		}
	}
}

func showRules() {
	fmt.Println("\n📖 BlackJack ルール")
	fmt.Println("==================")
	fmt.Println("• 目標: カードの合計を21に近づける（21を超えてはいけません）")
	fmt.Println("• 数字カード: 2-10はそのままの値")
	fmt.Println("• 絵札 (J, Q, K): 10点")
	fmt.Println("• エース (A): 1点または11点（有利な方を選択）")
	fmt.Println("• ディーラーは17以上になるまでカードを引く")
	fmt.Println("• 21に近い方が勝ち")
	fmt.Println("• 21を超えるとバスト（負け）")
	fmt.Println("• 同点の場合は引き分け")
}
