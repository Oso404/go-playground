package main

import (
	"fmt"
)

func main() {
	fmt.Println("Functions")
	a, b := 1, 2
	fmt.Println(add_2_nums(a, b))
	result, err := divide_2_nums(b, a)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(result)

	fmt.Println(add_many("random name", 1, 2, 3, 4, 5))

	defer_()
}

func add_2_nums(a int, b int) int {
	return a + b
}

func divide_2_nums(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("Cannot divide by 0!!!")
	}
	return (a / b), nil
}

//variadic functions
//functions that can take in any number of arguments of the same type by using ...
//arguments turned into a slice

func add_many(name string, nums ...int) int { ///nums ...int is turned into nums []int
	total := 0
	for _, val := range nums { //nums convered into slice of ints
		total += val
	}
	return total
}

func defer_() {
	defer fmt.Println("This should print last!")
	fmt.Println("This should print first!")
	fmt.Println("This should print second!")
	defer fmt.Println("This should print third!")
}

/*
functions are first class values and can be assigned like variables
golang functions support MULTIPLE return values e.g. (val,error)
golang doesnt throw exceptions...it's up to us to find exceptions and implement own errors (we return result and error and check to see if error is equal to nil)
IMPORTANT: Golang is always PASS BY VALUE; sometimes value may have ptr (slice, maps, etc) and only then will orig. caller be affected

defer keyword
defer statement delays execution of a function until the surrounding function returns
defers run the moment the function theyre in closes
defers run in LIFO order
*/
