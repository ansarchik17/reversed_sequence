package main

import "fmt"

func main() {
	result := ReverseSeq(5)
	fmt.Println(result)
}

func ReverseSeq(n int) []int {
	arr := make([]int, n)
	for i := 0; i < n; i++ {
		arr[i] = n - i
	}
	return arr
}
