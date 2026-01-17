package main

import (
	"fmt"
)

type Type int

func _append(slice *[]int, int ...int) {
	*slice = append(*slice, int...)
}

func main() {
	x := []int{1, 2, 3, 4}
	y := make([]int, 4)
	copy(y, x)
	fmt.Println(y)
}
