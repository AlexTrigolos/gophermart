package service

import (
	"errors"
	"fmt"
	"strconv"
)

func CheckLuna(str string) (bool, error) {
	num, err := strconv.Atoi(str)
	if err != nil {
		return false, err
	}

	fmt.Println(num)
	if num < 1 {
		return false, errors.New("не валидный номер")
	}

	iter := 0
	result := 0
	for range len(str) {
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
