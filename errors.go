package main

import (
	"errors"
	"fmt"
)

type RegistryError struct {
	Code    string
	Message string
}

func (r RegistryError) Error() string {
	return fmt.Sprintf("[%s] %s", r.Code, r.Message)
}

// Returns error if name is empty or yoe is negative
func RegisterDeveloper(name string, yoe int) (Developer, error) {
	if name == "" {
		return Developer{}, RegistryError{
			Code: "INVALID_NAME", Message: "name cannot be empty",
		}
	}
	if yoe < 0 {
		return Developer{}, RegistryError{
			Code: "INVALID_YOE", Message: "yoe cannot be negative",
		}
	}
	return Developer{Name: name, YOE: yoe, Level: "Junior"}, nil
}

// Returns error if id is less than 1
func GetDeveloperByID(id int) (Developer, error) {
	if id < 1 {
		return Developer{}, fmt.Errorf("GetDeveloperByID: invalid id %d", id)
	}
	// Simulating a DB fetch
	return Developer{Name: "Pradeep", YOE: 5, Level: "Mid-level"}, nil
}

func handleError(err error) {
	// Unwrap custom error type
	var regErr RegistryError
	if errors.As(err, &regErr) {
		fmt.Printf("Registration failed — Code: %s, Message: %s\n", regErr.Code, regErr.Message)
	} else {
		fmt.Println("Error:", err)
	}
}

func RunErrors() {
	fmt.Println("\n--- Error Handling Demo ---")

	// ❌ Empty name
	_, err := RegisterDeveloper("", 5)
	if err != nil {
		handleError(err)
	}

	// ❌ Negative yoe
	_, err = RegisterDeveloper("Pradeep", -1)
	if err != nil {
		handleError(err)
	}

	// ✅ Valid registration
	dev, err := RegisterDeveloper("Pradeep", 5)
	if err != nil {
		handleError(err)
	} else {
		fmt.Printf("Developer registered: %s\n", dev.Name)
	}

	// ❌ Invalid ID
	_, err = GetDeveloperByID(-1)
	if err != nil {
		handleError(err)
	}

	// ✅ Valid ID
	dev, err = GetDeveloperByID(1)
	if err != nil {
		handleError(err)
	} else {
		fmt.Printf("Developer found: %s, Level: %s\n", dev.Name, dev.Level)
	}
}
