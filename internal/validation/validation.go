package validation

import (
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	dateFormat       = "20060102"
	searchDateFormat = "02.01.2006"
	maxCommentLength = 1000
	maxTitleLength   = 255
	maxRepeatLength  = 128
)

func ValidationDate(date string) (time.Time, error) {
	return time.Parse(dateFormat, date)
}

func ValidationSearchDate(date string) (string, error) {
	t, err := time.Parse(searchDateFormat, date)
	if err != nil {
		return "", err
	}

	return t.Format(dateFormat), nil
}

func ValidationTitle(title string) error {
	if title == "" {
		return errors.New("title cannot be empty")
	}
	if utf8.RuneCountInString(title) > maxTitleLength {
		return errors.New("title cannot exceed 255 characters")
	}
	return nil
}

func ValidationComment(comment string) error {
	if utf8.RuneCountInString(comment) > maxCommentLength {
		return errors.New("comment cannot exceed 1000 characters")
	}
	return nil
}

func ValidationRepeat(repeat string) ([]string, error) {
	if len(repeat) > maxRepeatLength {
		return nil, errors.New("repeat cannot exceed 128 characters")
	}

	rep := strings.Fields(repeat)

	if len(rep) == 0 {
		return nil, errors.New("invalid repeat format")
	}

	if rep[0] != "d" && rep[0] != "w" && rep[0] != "m" && rep[0] != "y" {
		return nil, errors.New("invalid repeat format")
	}

	switch rep[0] {
	case "d":
		if len(rep) != 2 {
			return nil, errors.New("invalid repeat format")
		}
		d, err := strconv.Atoi(rep[1])
		if err != nil {
			return nil, errors.New("invalid repeat format")
		}
		if d < 1 || d > 400 {
			return nil, errors.New("invalid repeat format")
		}
	case "w":
		if len(rep) != 2 {
			return nil, errors.New("invalid repeat format")
		}
		if err := validateNumberList(rep[1], 1, 7, false); err != nil {
			return nil, err
		}
	case "m":
		if len(rep) < 2 || len(rep) > 3 {
			return nil, errors.New("invalid repeat format")
		}
		if err := validateNumberList(rep[1], 1, 31, true); err != nil {
			return nil, err
		}
		if len(rep) == 3 {
			if err := validateNumberList(rep[2], 1, 12, false); err != nil {
				return nil, err
			}
		}
	case "y":
		if len(rep) != 1 {
			return nil, errors.New("invalid repeat format")
		}
	}

	return rep, nil
}

func validateNumberList(value string, min, max int, allowLastDays bool) error {
	items := strings.Split(value, ",")
	if len(items) == 0 {
		return errors.New("invalid repeat format")
	}

	for _, item := range items {
		number, err := strconv.Atoi(item)
		if err != nil {
			return errors.New("invalid repeat format")
		}
		if allowLastDays && (number == -1 || number == -2) {
			continue
		}
		if number < min || number > max {
			return errors.New("invalid repeat format")
		}
	}

	return nil
}
