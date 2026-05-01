package minigames

import (
	"fmt"
	"math/rand"
)

var choose int
var stavka int
var balance int = 1000
var promocodes = map[string]bool{
	 "fff": true,
	 "5678": true,
	 "9999": true,
}
 
func CasinoGame() {
	for {
		fmt.Println("\nMenu choose the cmd")
		fmt.Println("(1). Start Game")
		fmt.Println("(2). Balance")
		fmt.Println("(3). Enter Promo")
		fmt.Scanln(&choose)

		switch choose {
		case 1:
			startGame()
		case 2:
			fmt.Println("Ваш баланс:", balance)
		case 3:
			enterPromocode()
		default:
			fmt.Println("Неизвестная команда")
		}
	}
}

func startGame() {
	fmt.Println("Введите вашу ставку:")
	fmt.Scanln(&stavka)

	if stavka < 10 {
		fmt.Println("Ошибка: ставка не может быть меньше 10")
		return
	}

	if stavka > balance {
		fmt.Println("Ошибка: недостаточно средств")
		return
	}

	num := rand.Intn(100) + 1
	fmt.Println("Выпало число:", num)

	if num >= 90 {
		balance += stavka + 45
		fmt.Println("Большой выигрыш!")
	} else if num >= 75 {
		balance += stavka + 25
		fmt.Println("Хороший выигрыш")
	} else if num >= 60 {
		balance += stavka + 15
		fmt.Println("Норм выигрыш")
	} else if num >= 55 {
		balance += stavka + 10
		fmt.Println("Маленький выигрыш")
	} else if num < 50 {
		balance -= stavka
		fmt.Println("Проигрыш")
	} else {
		fmt.Println("Ничего не произошло")
	}

	fmt.Println("Ваш баланс:", balance)
}
func enterPromocode() {
var code string

	fmt.Println("Введите промокод:")
	fmt.Scanln(&code)

	if promocodes[code] {
	   fmt.Println("Промокод активирован! +100 монет")
		balance += 100
		fmt.Printf("Ваш баланс: %d", balance)
		promocodes[code] = false
	} else {
		fmt.Println("Иди нахуй")
	}
}