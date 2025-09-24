package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	fmt.Println("🎉 Счётчик Дня Рождения Гоши Гошника 2025! 🎂")
	fmt.Println("===========================================")
	fmt.Println()

	// Дата рождения: 30 ноября 1987 года
	birthday := time.Date(1987, time.November, 30, 0, 0, 0, 0, time.Local)

	// День рождения в 2025 году
	birthday2025 := time.Date(2025, time.November, 30, 0, 0, 0, 0, time.Local)

	// Текущая дата
	now := time.Now()

	// Проверяем, не сегодня ли день рождения?
	if isTodayBirthday(now, birthday) {
		showBirthdayCelebration(now, birthday)
		os.Exit(0)
	}

	// Считаем дни до дня рождения
	daysLeft := calculateDaysLeft(now, birthday2025)

	// Показываем результат
	showCountdown(now, birthday2025, daysLeft, birthday)

	// Дополнительная информация
	showAdditionalInfo(now, birthday)
}

func isTodayBirthday(now time.Time, birthday time.Time) bool {
	return now.Month() == birthday.Month() && now.Day() == birthday.Day()
}
