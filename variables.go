package main // ← same package

import "fmt"

func RunVariables() {
	name := "Pradeep"
	age := 27
	yoe := 5

	months := calculateYearsToMonths(yoe)

	fmt.Printf("Name: %s, Age: %d, Years of C# experience: %d (%d months)\n", name, age, yoe, months)
}

func calculateYearsToMonths(years int) int {

	return years * 12
}
