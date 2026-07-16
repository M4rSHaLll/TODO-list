package api

import (
	"TODO-list/internal/validation"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (h *Handler) NextDateHandler(w http.ResponseWriter, r *http.Request) {
	now := r.URL.Query().Get("now")
	dstart := r.URL.Query().Get("date")
	repeat := r.URL.Query().Get("repeat")

	nowDate, err := validation.ValidationDate(now)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	next, err := NextDate(nowDate, dstart, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(next))
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	startDate, err := validation.ValidationDate(dstart)
	if err != nil {
		return "", err
	}

	rep, err := validation.ValidationRepeat(repeat)
	if err != nil {
		return "", err
	}

	switch rep[0] {
	case "d":
		days, err := strconv.Atoi(rep[1])
		if err != nil {
			return "", err
		}
		return nextDays(startDate, now, days)
	case "w":
		return nextWeeks(startDate, now, parseNumbers(rep[1]))
	case "m":
		var months []int
		if len(rep) == 3 {
			months = parseNumbers(rep[2])
		}
		return nextMonths(startDate, now, parseNumbers(rep[1]), months)
	case "y":
		return nextYears(startDate, now)
	default:
		return "", errors.New("invalid repeat format")
	}
}

func NearestDate(now time.Time, dstart string, repeat string) (string, error) {
	if dstart == "" {
		return now.Format(dateFormat), nil
	}

	startDate, err := validation.ValidationDate(dstart)
	if err != nil {
		return "", err
	}

	if repeat != "" {
		_, err = validation.ValidationRepeat(repeat)
		if err != nil {
			return "", err
		}
	}

	if AfterNow(startDate, now) || EquelNow(startDate, now) {
		return startDate.Format(dateFormat), nil
	}

	if !AfterNow(startDate, now) && repeat == "" {
		return now.Format(dateFormat), nil
	}

	return NextDate(now, dstart, repeat)
}

func nextDays(date, now time.Time, days int) (string, error) {
	for {
		date = date.AddDate(0, 0, days)
		if AfterNow(date, now) {
			return date.Format(dateFormat), nil
		}
	}
}

func nextYears(date, now time.Time) (string, error) {
	for {
		date = date.AddDate(1, 0, 0)
		if AfterNow(date, now) {
			return date.Format(dateFormat), nil
		}
	}
}

func nextWeeks(date, now time.Time, weekdays []int) (string, error) {
	date = laterDate(date, now)
	for {
		date = date.AddDate(0, 0, 1)
		weekday := int(date.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		if contains(weekdays, weekday) {
			return date.Format(dateFormat), nil
		}
	}
}

func nextMonths(date, now time.Time, days, months []int) (string, error) {
	date = laterDate(date, now)
	for {
		date = date.AddDate(0, 0, 1)
		if len(months) > 0 && !contains(months, int(date.Month())) {
			continue
		}

		lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, date.Location()).Day()
		for _, day := range days {
			switch day {
			case -1:
				day = lastDay
			case -2:
				day = lastDay - 1
			}
			if date.Day() == day {
				return date.Format(dateFormat), nil
			}
		}
	}
}

func parseNumbers(value string) []int {
	parts := strings.Split(value, ",")
	numbers := make([]int, 0, len(parts))
	for _, part := range parts {
		number, _ := strconv.Atoi(part)
		numbers = append(numbers, number)
	}
	return numbers
}

func contains(values []int, target int) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func laterDate(date, now time.Time) time.Time {
	if AfterNow(now, date) {
		return now
	}
	return date
}

func AfterNow(date, now time.Time) bool {
	return date.Format(dateFormat) > now.Format(dateFormat)
}

func EquelNow(date, now time.Time) bool {
	return date.Format(dateFormat) == now.Format(dateFormat)
}
