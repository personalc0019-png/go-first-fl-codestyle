package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// randint генерирует случайное число в заданном диапазоне.
func randint(min, max int) int {
	return rand.Intn(max-min) + min
}

// attack рассчитывает урон в зависимости от класса.
func attack(charName, charClass string) string {
	var damage int
	switch charClass {
	case "warrior":
		damage = 5 + randint(3, 5)
	case "mage":
		damage = 5 + randint(5, 10)
	case "healer":
		damage = 5 + randint(-3, -1)
	default:
		return "неизвестный класс персонажа"
	}
	return fmt.Sprintf("%s нанес урон противнику равный %d.", charName, damage)
}

// defence рассчитывает блокировку урона.
func defence(charName, charClass string) string {
	var block int
	switch charClass {
	case "warrior":
		block = 10 + randint(5, 10)
	case "mage":
		block = 10 + randint(-2, 2)
	case "healer":
		block = 10 + randint(2, 5)
	default:
		return "неизвестный класс персонажа"
	}
	return fmt.Sprintf("%s блокировал %d урона.", charName, block)
}

// special рассчитывает использование суперсилы.
func special(charName, charClass string) string {
	switch charClass {
	case "warrior":
		return fmt.Sprintf("%s применил специальное умение `Выносливость %d`", charName, 80+25)
	case "mage":
		return fmt.Sprintf("%s применил специальное умение `Атака %d`", charName, 5+40)
	case "healer":
		return fmt.Sprintf("%s применил специальное умение `Защита %d`", charName, 10+30)
	default:
		return "неизвестный класс персонажа"
	}
}

// startTraining управляет процессом тренировки.
func startTraining(charName, charClass string) string {
	switch charClass {
	case "warrior":
		fmt.Printf("%s, ты Воитель — отличный боец ближнего боя.\n", charName)
	case "mage":
		fmt.Printf("%s, ты Маг — превосходный укротитель стихий.\n", charName)
	case "healer":
		fmt.Printf("%s, ты Лекарь — чародей, способный исцелять раны.\n", charName)
	}

	fmt.Println("Потренируйся управлять своими навыками.")
	fmt.Println("Введи одну из команд: attack — чтобы атаковать, defence — чтобы блокировать, special — чтобы использовать суперсилу.")
	fmt.Println("Если не хочешь тренироваться, введи команду skip.")

	var cmd string
	for {
		fmt.Print("Введи команду: ")
		fmt.Scan(&cmd)
		cmd = strings.ToLower(cmd) // Чтобы команды работали в любом регистре

		if cmd == "skip" {
			break
		}

		switch cmd {
		case "attack":
			fmt.Println(attack(charName, charClass))
		case "defence":
			fmt.Println(defence(charName, charClass))
		case "special":
			fmt.Println(special(charName, charClass))
		default:
			fmt.Println("Неизвестная команда, попробуй еще раз.")
		}
	}

	return "тренировка окончена"
}

// choiceCharClass позволяет выбрать класс персонажа.
func choiceCharClass() string {
	var approveChoice string
	var charClass string

	for strings.ToLower(approveChoice) != "y" {
		fmt.Print("Выбери класс: Воитель — warrior, Маг — mage, Лекарь — healer: ")
		fmt.Scan(&charClass)
		charClass = strings.ToLower(charClass)

		switch charClass {
		case "warrior":
			fmt.Println("Воитель — дерзкий воин ближнего боя. Сильный, выносливый и отважный.")
		case "mage":
			fmt.Println("Маг — находчивый воин дальнего боя. Обладает высоким интеллектом.")
		case "healer":
			fmt.Println("Лекарь — могущественный заклинатель. Черпает силы из природы.")
		default:
			fmt.Println("Такого класса не существует.")
			continue
		}

		fmt.Print("Нажми (Y), чтобы подтвердить выбор, или любую другую кнопку для смены: ")
		fmt.Scan(&approveChoice)
	}
	return charClass
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("Приветствую тебя, искатель приключений!")
	var charName string
	fmt.Print("Прежде чем начать, назови себя: ")
	fmt.Scan(&charName)

	fmt.Printf("Здравствуй, %s!\n", charName)
	fmt.Println("Сейчас твоя выносливость — 80, атака — 5 и защита — 10.")

	charClass := choiceCharClass()
	fmt.Println(startTraining(charName, charClass))
}
