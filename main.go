package main

import (
	"fmt"
	"sort" // використовується для sortPlayersByRating
)

// глобальні змінні
var players []string
var scores map[string]int
var matchesPlayed map[string]int
var wins map[string]int
var losses map[string]int

func initializeSystem() {
	players = make([]string, 0)
	scores = make(map[string]int)
	matchesPlayed = make(map[string]int)
	wins = make(map[string]int)
	losses = make(map[string]int)
}

func registerPlayer(nickname string) bool {
	if playerExists(nickname) {
		fmt.Println("Гравець з таким ніком вже існує!")
		return false
	}
	players = append(players, nickname)

	scores[nickname] = 1000
	matchesPlayed[nickname] = 0
	wins[nickname] = 0
	losses[nickname] = 0

	fmt.Printf("Гравець \"%s\" успішно зареєстрований з рейтингом 1000!\n", nickname)
	return true
}

func removePlayer(nickname string) bool {
	index := findPlayerIndex(nickname)
	if index == -1 {
		fmt.Println("Гравця не знайдено.")
		return false
	}
	players = append(players[:index], players[index+1:]...) // Видаляємо зі слайсу, з'єднуємо частини до та після індексу
	// Видаляємо ключі з усіх мап
	delete(scores, nickname)
	delete(matchesPlayed, nickname)
	delete(wins, nickname)
	delete(losses, nickname)
	fmt.Printf("Гравець \"%s\" видалений із системи.\n", nickname)
	return true
}

func findPlayerIndex(nickname string) int {
	for i, p := range players {
		if p == nickname {
			return i
		}
	}
	return -1
}

func playerExists(nickname string) bool {
	_, exists := scores[nickname]
	return exists
}

func displayAllPlayers() {
	if len(players) == 0 {
		fmt.Println("Немає зареєстрованих гравців.")
		return
	}
	fmt.Println("\n--- Всі гравці ---")
	for i, p := range players {
		fmt.Printf("%d. %s - Рейтинг: %d | Матчів: %d | Перемог: %d | Поразок: %d\n", i+1, p, scores[p], matchesPlayed[p], wins[p], losses[p])
	}
}

func updateRating(nickname string, won bool, pointsChange int) {
	if !playerExists(nickname) {
		fmt.Println("Гравця не знайдено!")
		return
	}
	matchesPlayed[nickname]++
	if won {
		wins[nickname]++
		scores[nickname] += pointsChange
		fmt.Printf("Гравець \"%s\" переміг! Новий рейтинг: %d\n", nickname, scores[nickname])
	} else {
		losses[nickname]++
		scores[nickname] -= pointsChange
		fmt.Printf("Гравець \"%s\" програв. Новий рейтинг: %d\n", nickname, scores[nickname])
	}
}

func sortPlayersByRating() []string {
	//копіюємо слайс
	sorted := make([]string, len(players))
	copy(sorted, players)

	sort.Slice(sorted, func(i, j int) bool {
		return scores[sorted[i]] > scores[sorted[j]]
	})
	return sorted
}

func getTopPlayers(count int) []string {
	sorted := sortPlayersByRating()
	if count > len(sorted) {
		count = len(sorted)
	}
	return sorted[:count]
}

func findPlayersByRatingRange(minRating, maxRating int) []string {
	result := []string{}
	for _, p := range players {
		if scores[p] >= minRating && scores[p] <= maxRating {
			result = append(result, p)
		}
	}
	return result
}

func calculateAverageRating() float64 {
	if len(players) == 0 {
		return 0
	}
	sum := 0
	for _, p := range players {
		sum += scores[p]
	}
	return float64(sum) / float64(len(players))
}

func getBestPlayer() string {
	if len(players) == 0 {
		return ""
	}
	sorted := sortPlayersByRating()
	return sorted[0]
}

func getWorstPlayer() string {
	if len(players) == 0 {
		return ""
	}
	sorted := sortPlayersByRating()
	return sorted[len(sorted)-1]
}

func calculateWinRate(nickname string) float64 {
	if matchesPlayed[nickname] == 0 {
		return 0
	}
	return float64(wins[nickname]) / float64(matchesPlayed[nickname]) * 100
}

func displayPlayerStats(nickname string) {
	if !playerExists(nickname) {
		fmt.Println("Гравця не знайдено!")
		return
	}
	fmt.Printf("\nСтатистика гравця \"%s\":\n", nickname)
	fmt.Printf("Поточний рейтинг: %d\n", scores[nickname])
	fmt.Printf("Зіграно матчів: %d\n", matchesPlayed[nickname])
	fmt.Printf("Перемоги: %d | Поразки: %d\n", wins[nickname], losses[nickname])
	fmt.Printf("Відсоток перемог: %.1f%%\n", calculateWinRate(nickname))
}

func displaySystemStats() {
	if len(players) == 0 {
		fmt.Println("Немає гравців для статистики.")
		return
	}
	best := getBestPlayer()
	worst := getWorstPlayer()
	fmt.Println("\n--- Загальна статистика ---")
	fmt.Printf("Кількість гравців: %d\n", len(players))
	fmt.Printf("Середній рейтинг: %.2f\n", calculateAverageRating())
	fmt.Printf("Найкращий гравець: %s (%d)\n", best, scores[best])
	fmt.Printf("Найгірший гравець: %s (%d)\n", worst, scores[worst])
}

func displayMenu() {
	fmt.Println("\n=== Система рейтингу гравців ===")
	fmt.Println("1. Зареєструвати гравця")
	fmt.Println("2. Видалити гравця")
	fmt.Println("3. Оновити рейтинг після матчу")
	fmt.Println("4. Знайти гравця")
	fmt.Println("5. Показати всіх гравців")
	fmt.Println("6. Топ-10 гравців")
	fmt.Println("7. Пошук за діапазоном рейтингу")
	fmt.Println("8. Статистика гравця")
	fmt.Println("9. Загальна статистика")
	fmt.Println("10. Вихід")
}

func getStringInput(prompt string) string {
	var input string
	fmt.Print(prompt)
	fmt.Scanln(&input)
	return input
}

func getIntInput(prompt string) int {
	var num int
	fmt.Print(prompt)
	fmt.Scanln(&num)
	return num
}

func main() {
	initializeSystem()

	for {
		displayMenu()
		choice := getIntInput("> ")

		switch choice {
		case 1:
			nick := getStringInput("Введіть нікнейм гравця: ")
			registerPlayer(nick)

		case 2:
			nick := getStringInput("Введіть нікнейм гравця для видалення: ")
			removePlayer(nick)

		case 3:
			nick := getStringInput("Введіть нікнейм гравця: ")
			result := getIntInput("Гравець переміг чи програв? (1 - перемога, 0 - поразка): ")
			points := getIntInput("Введіть зміну рейтингу: ")
			updateRating(nick, result == 1, points)

		case 4:
			nick := getStringInput("Введіть нікнейм для пошуку: ")
			if playerExists(nick) {
				fmt.Printf("Гравця \"%s\" знайдено! Поточний рейтинг: %d\n", nick, scores[nick])
			} else {
				fmt.Println("Гравця не знайдено.")
			}

		case 5:
			displayAllPlayers()

		case 6:
			count := getIntInput("Введіть кількість гравців для відображення: ")
			top := getTopPlayers(count)
			fmt.Println("\n--- Топ гравців ---")
			for i, p := range top {
				fmt.Printf("%d. %s - %d очок\n", i+1, p, scores[p])
			}

		case 7:
			min := getIntInput("Мінімальний рейтинг: ")
			max := getIntInput("Максимальний рейтинг: ")
			result := findPlayersByRatingRange(min, max)
			fmt.Println("Гравці у цьому діапазоні:")
			for _, p := range result {
				fmt.Printf("%s (%d)\n", p, scores[p])
			}

		case 8:
			nick := getStringInput("Введіть нікнейм гравця: ")
			displayPlayerStats(nick)

		case 9:
			displaySystemStats()

		case 10:
			fmt.Println("До побачення!")
			return

		default:
			fmt.Println("Невірний вибір, спробуйте ще раз.")
		}
	}
}
