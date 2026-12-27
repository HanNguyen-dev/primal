package common

import "fmt"

func increment(value *int) {
	*value = *value + 1
}

func normIncrement(value int) {
	value = value + 1
}

func Pointer() {
	x := 11
	increment(&x)
	fmt.Printf("x is %d\n", x)

	y := 11
	normIncrement(y)
	fmt.Printf("y is %d\n", y)
}
