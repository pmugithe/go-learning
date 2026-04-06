package main

import (
	"errors"
	"fmt"
)

func DemoDefer() {
	// register 3 defers and show LIFO order
	defer fmt.Println("1st Print Statement with First in but last out LIFO 1st defer")
	defer fmt.Println("2nd Print Statement with First in but last out LIFO 2nd defer")
	defer fmt.Println("3rd Print Statement with First in but last out LIFO 3rd defer")

}
func SafeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered from panic: %v", r)
		}
	}()

	if b == 0 {
		panic("division by zero!")
	}
	return a / b, nil
}

// Simulate opening and closing a DB connection
func SimulateDBOperation(developerName string) error {
	// 1. "Open" DB connection
	fmt.Println("Opening DB connection")

	// 2. defer "Close" DB — runs after function returns
	defer fmt.Println("Closing DB connection")

	// 3. "Query" the DB
	fmt.Printf("Querying for: %s\n", developerName)

	// 4. If name is empty — return error
	if developerName == "" {
		return errors.New("developer name cannot be empty")
	}

	// 5. Print "Found developer: {name}"
	fmt.Printf("Found developer: %s\n", developerName)
	return nil
}
func RunDefers() {
	DemoDefer()

	fmt.Println("\n--- SimulateDBOperation (valid name) ---")
	if err := SimulateDBOperation("Pradeep"); err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\n--- SimulateDBOperation (empty name) ---")
	if err := SimulateDBOperation(""); err != nil {
		fmt.Println("Error:", err)
	}
}
