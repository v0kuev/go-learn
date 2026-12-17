package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	operation := readOperation(reader)
	numbers := readNumbers(reader)
	switch operation {
	case "SUM":
		fmt.Printf("Сумма: %.2f\n", operationSum(numbers))
	case "AVG":
		fmt.Printf("Среднее: %.2f\n", operationAvg(numbers))
	case "MED":
		fmt.Printf("Медиана: %.2f\n", operationMed(numbers))
	}
}

func readOperation(reader *bufio.Reader) string {
	for {
		fmt.Print("Выберите операцию (AVG/SUM/MED): ")
		op, _ := reader.ReadString('\n')
		op = strings.ToUpper(strings.TrimSpace(op))
		if op == "AVG" || op == "SUM" || op == "MED" {
			return op
		}
		fmt.Println("Неверная операция. Попробуйте еще раз.")
	}
}

func readNumbers(reader *bufio.Reader) []float64 {
	for {
		fmt.Print("Введите числа через запятую: ")

		getString, _ := reader.ReadString('\n')
		parts := strings.Split(getString, ",")
		numbers := make([]float64, 0, len(parts))
		isValid := true

		for _, val := range parts {
			num, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
			if err != nil {
				fmt.Printf("Некорректное число: %q\n", val)
				isValid = false
				break
			}

			numbers = append(numbers, num)
		}

		if isValid {
			return numbers
		}
	}
}

func operationSum(nums []float64) float64 {
	var total float64
	for _, val := range nums {
		total += val
	}
	return total
}

func operationAvg(nums []float64) float64 {
	var avg float64

	for _, val := range nums {
		avg += val
	}
	avg = avg / float64(len(nums))

	return avg
}

func operationMed(nums []float64) float64 {
	slices.Sort(nums)

	n := len(nums)
	mid := n / 2

	if n%2 == 0 {
		return (nums[mid-1] + nums[mid]) / 2
	}

	return nums[mid]
}
