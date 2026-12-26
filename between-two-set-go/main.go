package main

import (
	"fmt"
)

func gcd(a, b int32) (int32, error) {
	if a < 0 || b < 0 {
		return 0, fmt.Errorf("a or b can't be less than 0")
	}

	A := a
	B := b

	for B != 0 {
		A, B = B, A%B
	}
	return A, nil
}

func lcm(a, b int32) (int32, error) {
	myGcd, err := gcd(a, b)
	if err != nil {
		return 0, err
	}

	return (a / myGcd) * b, nil
}

func handleLoop(nums []int32, compute func(a, b int32) (int32, error)) (int32, error) {
	if len(nums) == 0 {
		return 0, fmt.Errorf("handleLoop: There is no number to compute")
	}

	result := nums[0]

	for _, item := range nums {

		newResult, err := compute(result, item)
		result = newResult
		if err != nil {
			return 0, fmt.Errorf("handleLoop: %v", err)
		}
	}
	return result, nil
}

func lcmSet(nums []int32) (int32, error) {
	return handleLoop(nums, lcm)
}

func gcdSet(nums []int32) (int32, error) {
	return handleLoop(nums, gcd)
}

func getTotalX(a, b []int32) int {
	lcm, err := lcmSet(a)

	if err != nil {
		fmt.Printf("My error")
		return 0
	}
	gcd, err := gcdSet(b)

	if err != nil {
		return 0
	}

	count := 0
	for i := lcm; i <= gcd; i += lcm {
		if gcd%i == 0 {
			count++
		}
	}
	return count

}

func expect(a, b []int32, expected int32) {
	actual := getTotalX(a, b)
	if actual != int(expected) {
		fmt.Printf("expected %d, but got %d\n", expected, actual)
		return
	}
	fmt.Println("Looking good")
}

func main() {
	expect([]int32{2, 6}, []int32{24, 36}, 2)
	expect([]int32{2, 4}, []int32{16, 32, 96}, 3)
	expect([]int32{3, 4}, []int32{18, 24}, 0)
	expect([]int32{1}, []int32{100}, 9)
}
