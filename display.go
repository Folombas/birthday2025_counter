package main

import (
	"fmt"
	"time"
)

// showCountdown отображает основной отсчет
func showCountdown(now time.Time, birthday2025 time.Time, daysLeft int, birthday time.Time) {
	fmt.Printf("📅 Сегодня: %s\n", formatDate(now))
	fmt.Printf("🎂 День рождения: %s\n", formatDate(birthday2025))
	fmt.Println()

	// Анимация обратного отсчета
	fmt.Print("🔄 Подсчет дней ")
	for i := 0; i < 3; i++ {
		fmt.Print(".")
		time.Sleep(300 * time.Millisecond)
	}
	fmt.Println()
	fmt.Println()

	// Основное сообщение
	if daysLeft > 0 {
		fmt.Printf("🎉 До Дня Рождения Гоши Гошника осталось %d дней! 🎉\n", daysLeft)
	} else {
		fmt.Printf("🎊 Ура! День Рождения Гоши Гошника сегодня! 🎊\n")
	}
	fmt.Println()
}

// showBirthdayCelebration показывает праздничное сообщение
func showBirthdayCelebration(now time.Time, birthday time.Time) {
	age := calculateAge(now, birthday)

	fmt.Println("🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊")
	fmt.Printf("   🥳 СЕГОДНЯ ДЕНЬ РОЖДЕНИЯ! 🥳\n")
	fmt.Printf("   Гоше Гошнику исполняется %d лет! 🎂\n", age)
	fmt.Println("🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊")
	fmt.Println()

	// Праздничная анимация
	celebrate := []string{"🎉", "🎊", "🥳", "🎂", "🎁", "✨"}
	for i := 0; i < 10; i++ {
		fmt.Printf("\r%s Поздравляем! %s", celebrate[i%len(celebrate)], celebrate[(i+1)%len(celebrate)])
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Println()
}

// showAdditionalInfo показывает дополнительную информацию
func showAdditionalInfo(now time.Time, birthday time.Time) {
	info := getBirthdayInfo(now, birthday)

	fmt.Println()
	fmt.Println("📊 Дополнительная информация:")
	fmt.Println("────────────────────────────")
	fmt.Printf("👤 Текущий возраст: %d лет\n", info["current_age"])
	fmt.Printf("🎯 Исполнится: %d лет\n", info["next_age"])
	fmt.Printf("♐ Знак зодиака: %s\n", info["zodiac"])
	fmt.Printf("🐇 Китайский зодиак: %s\n", info["chinese_zodiac"])

	if years := info["years_to_jubilee"].(int); years > 0 {
		fmt.Printf("🏆 До следующего юбилея: %d лет\n", years)
	} else {
		fmt.Printf("🎊 Следующий юбилей! 🎊\n")
	}

	// Прогресс до следующего дня рождения
	progress := calculateYearProgress(now, birthday)
	fmt.Printf("📈 Прогресс года: %.1f%%\n", progress)
	fmt.Println()

	// Мотивационное сообщение
	showMotivationalMessage(info["next_age"].(int))
}

// calculateYearProgress вычисляет прогресс года до дня рождения
func calculateYearProgress(now time.Time, birthday time.Time) float64 {
	lastBirthday := time.Date(now.Year(), birthday.Month(), birthday.Day(), 0, 0, 0, 0, time.Local)
	if now.Before(lastBirthday) {
		lastBirthday = time.Date(now.Year()-1, birthday.Month(), birthday.Day(), 0, 0, 0, 0, time.Local)
	}

	nextBirthday := lastBirthday.AddDate(1, 0, 0)
	totalDays := nextBirthday.Sub(lastBirthday).Hours() / 24
	passedDays := now.Sub(lastBirthday).Hours() / 24

	return (passedDays / totalDays) * 100
}

// showMotivationalMessage показывает мотивационное сообщение
func showMotivationalMessage(nextAge int) {
	messages := []string{
		"💫 Жизнь - это праздник! Наслаждайся каждым днем!",
		"🚀 Готовься к новым свершениям в новом возрасте!",
		"🌟 Каждый день - это возможность стать лучше!",
		"🎯 Мечтай смело! Впереди целый год возможностей!",
		"✨ Пусть каждый день приносит радость и вдохновение!",
	}

	// Выбираем сообщение в зависимости от возраста
	index := nextAge % len(messages)
	fmt.Printf("💭 %s\n", messages[index])
}
