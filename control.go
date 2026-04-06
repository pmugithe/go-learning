package main

import "fmt"

func RunControl() {
	var years int
	fmt.Print("Enter your years of experience: ")
	fmt.Scan(&years) // Go to the memory address of years and store the input there

	level, months := getDeveloperInfo(years)

	fmt.Printf("Level: %s\n", level)
	fmt.Printf("Total months of experience: %d\n", months)

	// For loop — print each year
	for i := 1; i <= years; i++ {
		fmt.Printf("Year %d: %d months\n", i, i*12)
	}
}

func getDeveloperInfo(years int) (string, int) {
	if years == 0 {
		return "No experience entered", 0
	}

	var level string

	switch {
	case years <= 2:
		level = "Junior Developer"
	case years <= 5:
		level = "Mid-level Developer"
	case years > 5 && years <= 10:
		level = "Principal Developer"
	default:
		level = "Senior Developer"
	}

	return level, years * 12
}
