package main

import "fmt"

func main() {
	number := []int{ 66,50, 75, 20, 32, 90}
	addNumber := 88
	
	posisi66 := 0
	for i := 0; i < len(number); i++ {
		if number[i] == 66 {
			posisi66 = i
			break
		}
	}

	number = append(number[:posisi66], append([]int{addNumber}, number[posisi66:]...)...)

	for i := 0; i < len(number); i++ {
		fmt.Println(number[i])
	}
}