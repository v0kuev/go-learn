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

func getData() (string, string, float64, error) {
	var sourceCurrency, targetCurrency string
	var sum float64

	fmt.Printf("Введите исходную валюту: (%s, %s, %s)\n", rub, usd, eur)
	fmt.Scan(&sourceCurrency)
	switch sourceCurrency {
	case rub:
		fmt.Printf("Введите целевую валюту: (%s, %s)\n", usd, eur)
		fmt.Scan(&targetCurrency)
		switch targetCurrency {
		case usd, eur:
		default:
			return "", "", 0, errors.New("CURRENCY_NOT_CORRECT")
		}
	case usd:
		fmt.Printf("Введите целевую валюту: (%s, %s)\n", rub, eur)
		fmt.Scan(&targetCurrency)
		switch targetCurrency {
		case rub, eur:
		default:
			return "", "", 0, errors.New("CURRENCY_NOT_CORRECT")
		}

	case eur:
		fmt.Printf("Введите целевую валюту: (%s, %s)\n", rub, usd)
		fmt.Scan(&targetCurrency)
		switch targetCurrency {
		case usd, rub:
		default:
			return "", "", 0, errors.New("CURRENCY_NOT_CORRECT")
		}
	default:
		return "", "", 0, errors.New("CURRENCY_NOT_CORRECT")
	}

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
