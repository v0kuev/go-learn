package main

import (
	"fmt"
)

const (
	rub = "RUB"
	usd = "USD"
	eur = "EUR"
)

type CurrencyMap = map[string]float64

func main() {
	fmt.Println("__Конвертер валюты__")
	currency := CurrencyMap{"USD": 1, "EUR": 0.93, "RUB": 83}
	for {
		sourceCurrency, targetCurrency, sum, err := getData()
		if err != nil {
			fmt.Print(err)
			continue
		}
		total, err := converter(sum, sourceCurrency, targetCurrency, &currency)
		if err != nil {
			fmt.Print(err)
			continue
		}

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
				return input
			}
		}

		fmt.Println("Неверная валюта, попробуйте ещё раз.")
	}
}

func readSum() float64 {
	var sum float64
	for {
		fmt.Println("Введите сумму:")
		_, err := fmt.Scan(&sum)

		if err == nil && sum > 0 {
			return sum
		}
		if err != nil {
			var trash string
			fmt.Scan(&trash)
		}

		fmt.Println("Некорректная сумма. Введите число больше 0.")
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

	sum := readSum()

	return sourceCurrency, targetCurrency, sum, nil
}

func converter(sum float64, currSource, currTarget string, currency *CurrencyMap) (float64, error) {
	sourceRate, okSource := (*currency)[currSource]
	targetRate, okTarget := (*currency)[currTarget]

	if !okSource || !okTarget || sourceRate == 0 {
		return 0, fmt.Errorf("неподдерживаемая валюта")
	}

	total := sum * (targetRate / sourceRate)
	return total, nil
}
