package main

import (
	"Binary_Search_mk1/solution"
	"fmt"
	//"github.com/samber/lo"
	//	"strings"
)

func main() {
	arr := []int{1, 3, 5, 7, 9, 11, 13}
	target := 9
	fmt.Println(solution.BinarySearch(arr, target)) // Output: 3
}
