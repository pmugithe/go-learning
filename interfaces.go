package main

import "fmt"

type TeamMember interface {
	Introduce() string
	Contribute() string
	GetSalary() float64
}

func OnboardMember(m TeamMember) {
	fmt.Println(m.Introduce())
	fmt.Println(m.Contribute())
	fmt.Printf("Salary: $%.2f\n", m.GetSalary())
}

func RunInterfaces() {
	fmt.Println("--- Onboarding Developer ---")
	dev := Developer{
		Name:     "Pradeep",
		YOE:      5,
		Level:    "Mid-level",
		Language: "Go",
		Salary:   95000.00,
	}

	fmt.Println("--- Onboarding Designer ---")
	des := Designer{
		Name:   "Alex",
		YOE:    3,
		Salary: 85000.00,
	}

	// Both go into same function — because both satisfy TeamMember
	OnboardMember(dev)
	OnboardMember(des)

}
