package main

import (
	"fmt"
	"time"
)

// formatDate красиво форматирует дату
func formatDate(date time.Time) string {
	months := []string{
		"января", "февраля", "марта", "апреля", "мая", "июня",
		"июля", "августа", "сентября", "октября", "ноября", "декабря",
	}

	weekdays := []string{
		"воскресенье", "понедельник", "вторник", "среда",
		"четверг", "пятница", "суббота",
	}

	return fmt.Sprintf("%d %s %d года, %s",
		date.Day(),
		months[date.Month()-1],
		date.Year(),
		weekdays[date.Weekday()])
}

// showCountdownAnimation показывает анимацию отсчета
func showCountdownAnimation(days int) {
	fmt.Println()
	fmt.Println("⏳ Обратный отсчет:")

	for i := days; i >= 0; i-- {
		if i > 0 {
			fmt.Printf("\r🕐 Осталось %d дней...", i)
		} else {
			fmt.Printf("\r🎉 СЕГОДНЯ ДЕНЬ РОЖДЕНИЯ! 🎉")
		}

		if i > 0 {
			// Замедляем анимацию в последние 10 дней
			sleepTime := 100
			if i <= 10 {
				sleepTime = 500
			}
			time.Sleep(time.Duration(sleepTime) * time.Millisecond)
		}
	}
	fmt.Println()
}

// getSeasonEmoji возвращает эмодзи для текущего сезона
func getSeasonEmoji(month time.Month) string {
	switch month {
	case time.December, time.January, time.February:
		return "⛄"
	case time.March, time.April, time.May:
		return "🌷"
	case time.June, time.July, time.August:
		return "☀️"
	case time.September, time.October, time.November:
		return "🍁"
	default:
		return "📅"
	}
}
