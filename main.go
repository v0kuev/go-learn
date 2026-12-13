package main

import "fmt"

func main() {
	fmt.Println("__Конвертер валюты__")
	sum := getSend()
	fmt.Print(sum)
}

func getSend() float64 {
	var sum float64
	fmt.Println("Введите сумму:")
	fmt.Scan(&sum)
	return sum
}

func converter(sum float64, currMain string, currTarget string) {
}
