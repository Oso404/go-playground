package main

import "fmt"

func main() {
	fmt.Println("Hello world!")

	var x int = 8
	var s string = "hello"
	y := 8
	z := "world"

	fmt.Println(x, s, y, z)

	const name = "Julio"

	if x > 10 {
		fmt.Println("x is greater than 10")
	} else if x < 10 {
		fmt.Println("x is less than 10")
	} else {
		fmt.Println("x is equal to 10")
	}

	if x == 8 {
		fmt.Println("x is equal to 8")
	}

	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

	age := 0

	for age < 23 {
		fmt.Println(age)
		age++
	}

	fmt.Println("age", age)
	a, c := sum(2, 2)
	fmt.Println(a, c)
	d, f := divide(21, 2)
	fmt.Println(d, f)

	result, err := doSomething(5)
	if err != nil {
		fmt.Println("Failed: ", err)
	}
	fmt.Println("Success:", result)
}

func sum(a int, b int) (int, int) {
	return a + b, 3
}

func divide(a int, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("Cannot divide by 0!")
	}
	return a / b, nil
}

func doSomething(input int) (string, error) {
	if input < 0 {
		return "", fmt.Errorf("input cannot be negative %d", input)
	}
	return fmt.Sprintf("Processed %d", input), nil
}

/*
package main -> go code is organized into packages (similar to modules/libraries) which helps to reuse code
package main -> entry point for go compiler
package main -> essentially saying "this is the main package not a library"
import "fmt" -> fmt (format) i/o library package

go run vs go build commands
go run -> quickly compiles and executes a Go prog in one step
go run -> executable file immediately runs and not  left behind
go build -> compiles and generates an executable

var x int = 8 -> explicit declaration (x can only hold type int moving foward)
var x = 8 -> implicit declaration (x can only hold type int moving foward)
x := 8 -> implicit declaration type inferred (shorthand declaration)
IMPORTANT: in Golang ALL declared variables must be used

for loop
classic for loop
IMPORTANT: while keyword does not exist in Golang, to create while loop we use for keyword

Error Handling
Golang is a unique language in terms of the way it handles errors
Golang doesnt throw exceptions, its our job to return errors and check for errors
Rule of Thumb: "If a function can fail, it should return (value,error). If you call a function that returns an error, check it immediately!"



*/
