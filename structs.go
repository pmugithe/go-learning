package main

import "fmt"

// ✅ Struct at package level — visible to everything -- always outside or at package levels
type Developer struct {
	Name     string
	YOE      int
	Level    string
	Language string
	Salary   float64
}

// ✅ Value receiver — just reading, not modifying, no need to pass var into method,
// Since receiver can access everything or every field.
func (dev Developer) Introduce() string {
	return fmt.Sprintf("Hi I'm %s, a Developer with %d years experience", dev.Name, dev.YOE)
}

// ✅ Pointer receiver — modifying the struct
func (dev *Developer) Promote() {
	switch dev.Level {
	case "Junior":
		dev.Level = "Mid-level"
	case "Mid-level":
		dev.Level = "Senior"
	case "Senior":
		dev.Level = "Principal"
	default:
		fmt.Println("Already at the top level!")
	}
}

// ✅ Value receiver — just calculating, not modifying
func (dev Developer) ExperienceInMonths() int {
	return dev.YOE * 12
}
func (dev Developer) Contribute() string {
	return "Contribution"
}

func (dev Developer) GetSalary() float64 {
	return dev.Salary
}

func RunStructs() {
	fmt.Println("Inside Structs.go -----")

	dev := Developer{
		Name:     "Pradeep",
		YOE:      5,
		Level:    "Mid-level",
		Language: "C#",
		Salary:   11000,
	}
	if dev.Name != "" {
		// Call methods ON the instance
		dev.Introduce()
	}

	fmt.Println("Months of experience:", dev.ExperienceInMonths())

	fmt.Println("Current Level:", dev.Level)
	dev.Promote()
	fmt.Println("After Promotion:", dev.Level)
	dev.Promote()
	fmt.Println(dev.Level) // Senior?

	dev.Promote()
	fmt.Println(dev.Level) // Principal?

	dev.Promote()
	fmt.Println(dev.Level) // Already at top?
}
