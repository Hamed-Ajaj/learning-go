package main

import "fmt"

func main() {
	emptArray := make([]int, 2, 10)
	emptArray = append(emptArray, 2)
	fmt.Println(len(emptArray), cap(emptArray), emptArray)
}
