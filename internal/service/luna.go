package service

import (
	"errors"
)

func CheckLuna(num int) (bool, error) {
	if num < 1 {
		return false, errors.New("не валидный номер")
	}

	iter := 0
	result := 0
	for num > 0 {
		iterNum := num % 10
		if iter%2 == 1 {
			iterNum *= 2
			if iterNum > 9 {
				iterNum -= 9
			}
		}
		result += iterNum
		num /= 10
		iter++
	}
	return result%10 == 0, nil
}
