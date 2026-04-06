package main

import "fmt"

func main() {
	// Explicit type (like C#)
	var name string = "Gopher"
	var age int = 25

	// Short declaration — Go infers the type (most common)
	city := "San Francisco"
	salary := 95000.50

	// Multiple assignment
	x, y := 10, 20

	// Constants
	const MaxRetries = 3

	fmt.Println(name, age, city, salary, x, y, MaxRetries)

	// This WILL fail to compile
	//a := 10  // declared but not used ❌

	// This compiles
	b := 10
	fmt.Println(b) // ✅
	//fmt.Print("before Variables --- ")
	RunVariables()

	fmt.Print("Calling control.go \n")

	RunControl()

	fmt.Println("Calling structs.go --- ")
	RunStructs()
	fmt.Println("Calling RunInterfaces.go --- ")
	RunInterfaces()
	result, err := Divide(10, 5)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Divide result:", result)
	}

	fmt.Print("Defers--\n")
	RunDefers()

	fmt.Print("Concurrency -- -- \n")
	RunConcurrency()

	fmt.Print("Channel -- -- \n")
	RunChannel()
}

func Divide(i1 int, i2 int) (int, error) {
	if i2 == 0 {
		return 0, fmt.Errorf("division by zero is not possible")
	}
	return i1 / i2, nil
}
