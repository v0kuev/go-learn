package main

import "fmt"

func main() {
	const UsdToEur = 0.93
	const UsdToRub = 82.97
	const EurToRub = UsdToRub / UsdToEur

	fmt.Println(EurToRub)
}
