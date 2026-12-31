package main

import "fmt"

func usageAnonymousFunc() {
	myFunc := func() {
		fmt.Println("hello sir")

	}
	myFunc()
	sum := func(number ...int) int {
		var total int
		for _, item := range number {
			total += item
		}
		return total
	}(1, 2, 3, 4, 5)
	println(sum)
}
