package common

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

type QueryError struct {
	Query string
	Err   error
}

func (e *QueryError) Error() string {
	return e.Query + ": " + e.Err.Error()
}

func handleOne() error {
	return fmt.Errorf("My Error")
}

func handleTwo() error {
	return ErrNotFound
}

func handleThree() error {
	return &QueryError{
		Query: "Earth Query",
		Err:   fmt.Errorf("Earth error"),
	}
}

func MyErrors() {
	if err := handleOne(); err != nil {
		fmt.Printf("handleOne error: %v\n", err)
	}

	err := handleTwo()
	if err == ErrNotFound {
		fmt.Printf("handleTwo error: %v\n", err)
	}

	if errors.Is(err, ErrNotFound) {
		fmt.Printf("handleTwo error: %v\n", err)
	}

	err = handleThree()
	if e, ok := err.(*QueryError); ok {
		fmt.Printf("handleThree error: %v\n", e)
	}

	var e *QueryError
	if errors.As(err, &e) {
		fmt.Printf("handleThree error: %v\n", e)
	}
}
