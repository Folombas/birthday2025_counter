package main

import (
	"fmt"
	"time"
)

// calculateDaysLeft вычисляет количество дней до дня рождения
func calculateDaysLeft(now time.Time, birthday2025 time.Time) int {
	// Если день рождения в 2025 году уже прошел, считаем до 2026 года
	if now.After(birthday2025) {
		birthday2026 := time.Date(2026, time.November, 30, 0, 0, 0, 0, time.Local)
		days := int(birthday2026.Sub(now).Hours() / 24)
		fmt.Println("🎯 День рождения 2025 года уже прошел! Считаем до 2026 года...")
		return days
	}

	days := int(birthday2025.Sub(now).Hours() / 24)
	return days
}

// calculateAge вычисляет возраст
func calculateAge(now time.Time, birthday time.Time) int {
	age := now.Year() - birthday.Year()

	// Если день рождения в этом году еще не наступил
	if now.YearDay() < birthday.YearDay() {
		age--
	}

	return age
}

// getBirthdayInfo возвращает дополнительную информацию о дне рождения
func getBirthdayInfo(now time.Time, birthday time.Time) map[string]interface{} {
	age := calculateAge(now, birthday)
	nextAge := age + 1

	// Знак зодиака (Стрелец)
	zodiac := "♐ Стрелец"

	// Китайский зодиак (1987 - год Кролика)
	chineseZodiac := "🐇 Кролик"

	// До следующего юбилея
	yearsToJubilee := 5 - (nextAge % 5)
	if yearsToJubilee == 5 {
		yearsToJubilee = 0
	}

	return map[string]interface{}{
		"current_age":     age,
		"next_age":        nextAge,
		"zodiac":          zodiac,
		"chinese_zodiac":  chineseZodiac,
		"years_to_jubilee": yearsToJubilee,
	}
}
