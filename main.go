package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

func main() {
	fmt.Println("___ Калькулятор ИМТ ___")

	for {
		height, weight, err := getUserInput()
		if err != nil {
			fmt.Println(err)
			continue
		}

		IMT := calculateIMT(height, weight)
		switch {
		case IMT < 16:
			fmt.Println("У вас сильный дефицит массы тела")
		case IMT < 18.5:
			fmt.Println("У вас нормальный вес")
		case IMT < 25:
			fmt.Println("У вас избыточный вес")
		case IMT < 30:
		default:
			fmt.Println("У вас степень ожирения")
		}

		isContinue := askToContinue()

		if !isContinue {
			break
		}
	}
}

func getUserInput() (float64, float64, error) {
	var height, weight float64

	fmt.Print("Введите Ваш рост в сантиметрах: ")
	fmt.Scan(&height)
	if height <= 0 {
		return 0, 0, errors.New("рост задан некорректно")
	}

	fmt.Print("Введите Ваш вес в килограммах: ")
	fmt.Scan(&weight)
	if weight <= 0 {
		return 0, 0, errors.New("масса задана некорректно")
	}

	return height, weight, nil
}

func calculateIMT(height, weight float64) float64 {
	return weight / math.Pow(height/100, 2)
}

func askToContinue() bool {
	for {
		answer := ""

		fmt.Print("Вы хотите ввести новые значения? (y/n): ")
		fmt.Scan(&answer)

		switch strings.ToLower(answer) {
		case "y":
			return true
		case "n":
			return false
		}
	}
}
