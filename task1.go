package main

import (
	"fmt"
	"strings"
	"time"
)

const CalWidth = 21 // Seven cells of three characters each.

func PrintCalendar(year int, month time.Month, mark int) {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)

	title := fmt.Sprintf("%s %d", first.Month(), first.Year())
	padding := (CalWidth - len(title)) / 2
	if padding > 0 {
		fmt.Print(strings.Repeat(" ", padding))
	}
	fmt.Println(title)
	fmt.Println(" Mo Tu We Th Fr Sa Su")

	// Go numbers Sunday as 0. Shift the columns so Monday comes first.
	firstColumn := (int(first.Weekday()) + 6) % 7
	fmt.Print(strings.Repeat(" ", firstColumn*3))
	for day := 1; day <= last.Day(); day++ {
		if day == mark {
			fmt.Printf("%3s", fmt.Sprintf("*%d", day))
		} else {
			fmt.Printf("%3d", day)
		}
		if (firstColumn+day)%7 == 0 || day == last.Day() {
			fmt.Println()
		}
	}
}

func CountDays(year int, month time.Month) (workdays, weekend int) {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	for date := first; !date.After(last); date = date.AddDate(0, 0, 1) {
		switch date.Weekday() {
		case time.Saturday, time.Sunday:
			weekend++
		default:
			workdays++
		}
	}
	return workdays, weekend
}

func main() {
	PrintCalendar(2026, time.September, 15)
	fmt.Println()
	PrintCalendar(2026, time.November, 0)
	fmt.Println()
	PrintCalendar(2027, time.February, 0)
	fmt.Println()

	workdays, weekend := CountDays(2026, time.September)
	fmt.Printf("September 2026: %d workdays, %d weekend days\n", workdays, weekend)
	workdays, weekend = CountDays(2027, time.February)
	fmt.Printf("February 2027: %d workdays, %d weekend days\n", workdays, weekend)
}
