package main

import (
	"errors"
	"fmt"
)

const (
	rub = "RUB"
	usd = "USD"
	eur = "EUR"
)

func main() {
	fmt.Println("__Конвертер валюты__")
	for {
		sourceCurrency, targetCurrency, sum, err := getData()
		if err != nil {
			fmt.Print(err)
			continue
		}
		total := converter(sum, sourceCurrency, targetCurrency)

		fmt.Print(total)
		break
	}
}

func readCurrency(allowed ...string) string {
	var input string
	for {
		fmt.Print("Введите валюту (", allowed, "): ")
		fmt.Scan(&input)

		for _, item := range allowed {
			if input == item {
				return input // нашли совпадение — возвращаем и выходим
			}
		}

		fmt.Println("Неверная валюта, попробуйте ещё раз.")
	}
}

func getData() (string, string, float64, error) {
	fmt.Println("Исходная валюта:")
	sourceCurrency := readCurrency(rub, usd, eur)

	fmt.Println("Целевая валюта:")
	var targetCurrency string
	switch sourceCurrency {
	case rub:
		targetCurrency = readCurrency(usd, eur)
	case usd:
		targetCurrency = readCurrency(rub, eur)
	case eur:
		targetCurrency = readCurrency(rub, usd)
	}

	var sum float64
	fmt.Println("Введите сумму:")
	fmt.Scan(&sum)
	if sum <= 0 {
		return "", "", 0, errors.New("SUM_NOT_CORRECT")
	}

	return sourceCurrency, targetCurrency, sum, nil
}

func converter(sum float64, currSource string, currTarget string) float64 {
	const (
		UsdToRub = 83
		UsdToEur = 0.93
		EurToRub = UsdToRub / UsdToEur
	)
	var total float64

	switch currSource {
	case rub:
		if currTarget == usd {
			total = sum / UsdToRub
		} else {
			total = sum / EurToRub
		}
	case usd:
		if currTarget == rub {
			total = sum * UsdToRub
		} else {
			total = sum * UsdToEur
		}
	case eur:
		if currTarget == rub {
			total = sum * EurToRub
		} else {
			total = sum / UsdToEur
		}
	}

	return total
}
