package main

import "fmt"

func main() {
	number := []int{50, 75, 66, 20, 32, 90}
	addNumber := []int{88}

	getnumber := append([]int{}, number[:3]...) 
	fmt.Println(getnumber)
	lastNumber := number[3:]

	getnumber = append(getnumber, addNumber...)
	number = append(getnumber, lastNumber...)

	for i := 0; i < len(number); i++ {
		fmt.Println(number[i])
	}
}
