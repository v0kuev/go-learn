package main

import "fmt"

func main() {
	fmt.Println("__Конвертер валюты__")
	getSend()
}

func getSend() {
	var sum float64
	fmt.Println("Введите сумму:")
	fmt.Scan(&sum)
}

func converter(sum, currMain, currTarget float64) {
}
