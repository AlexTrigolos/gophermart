package service

import (
	"errors"
)

// CheckLuna проверяет номер заказа по алгоритму Луна.
// Номер — строка цифр произвольной длины, поэтому ведущие нули сохраняются.
func CheckLuna(num string) (bool, error) {
	if num == "" {
		return false, errors.New("не валидный номер")
	}

	digits := make([]int, 0, len(num))
	nonZero := false
	for i := 0; i < len(num); i++ {
		c := num[i]
		if c < '0' || c > '9' {
			return false, errors.New("не валидный номер")
		}
		d := int(c - '0')
		if d != 0 {
			nonZero = true
		}
		digits = append(digits, d)
	}
	if !nonZero {
		return false, errors.New("не валидный номер")
	}

	sum := 0
	double := false
	for i := len(digits) - 1; i >= 0; i-- {
		d := digits[i]
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0, nil
}
