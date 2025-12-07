package main

import (
	"errors"
	"fmt"
)

// appError is a custom error type.
type appError struct {
	err     error
	message string
	code    int
}

// Error implements the error interface.
func (e *appError) Error() string {
	return fmt.Sprintf("Code: %d, Message: %s, Original error: %v", e.code, e.message, e.err)
}

// Temporary returns false if the code is 9.
func (e *appError) Temporary() bool {
	return e.code != 9
}

// checkFlag returns an appError if flag is false, otherwise a default error.
func checkFlag(flag bool) error {
	if !flag {
		// Return a pointer to the custom error type.
		return &appError{
			err:     errors.New("flag was false"),
			message: "flag must be true",
			code:    9, // This will make Temporary() return false
		}
	}
	// Return a default error.
	return errors.New("default error from checkFlag")
}

func main() {
	// Call the checkFlag function.
	err := checkFlag(false) // Пример с пользовательской ошибкой
	// err := checkFlag(true) // Пример с обычной ошибкой

	if err != nil {
		fmt.Println("Error occurred:", err)

		// Check if the error has a Temporary method.
		// We use type assertion to check if err is of type *appError.
		// A more robust way is to use errors.As for checking interfaces.
		var tempErr interface{ Temporary() bool }
		if errors.As(err, &tempErr) {
			if tempErr.Temporary() {
				fmt.Println("This error is considered temporary.")
			} else {
				fmt.Println("This error is considered NOT temporary.")
			}
		} else {
			// If the error doesn't have a Temporary method, assume it's not temporary.
			fmt.Println("Error does not have a Temporary method, assuming NOT temporary.")
		}
		return
	}

	fmt.Println("No error occurred.")
}
