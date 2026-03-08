package main

import "fmt"

func main() {
	fmt.Println("Pointers")
	x := 10
	p := &x
	fmt.Println("Value of x:", x, "lives in", &x)
	fmt.Println("Pointer value:", p)
	fmt.Println("Dereferencing Pointer:", *p)
	*p = 20
	fmt.Println("Value of x:", x, "lives in", &x)
	//pointers are values so pointers can be copied
	new_ptr := p
	*new_ptr = 8
	fmt.Println(x)
	money := 10
	fmt.Println(money)
	modify_orig(&money)
	fmt.Println(money)
	//double pointers
	age := 23
	fmt.Println("Address of age:", &age)
	fmt.Println("Age before double ptr", age)
	np := &age
	modify_orig_double(&np)
	fmt.Println("Age after double ptr", age)
	var nil_ptr *int
	fmt.Println(nil_ptr)

}

func modify_orig(orig *int) {
	*orig = 100
}
func modify_orig_double(orig **int) {
	//**int is a pointer -> pointer -> int
	//so do we pass it an address to *int (&*int) or just *int variable? address of *int
	fmt.Println("Double pointer testing")
	orignal_value := **orig
	single_pointer := *orig
	double_pointer := orig
	fmt.Println(orignal_value)  //should be original value of 23
	fmt.Println(single_pointer) //should be address of original value of 23
	fmt.Println(double_pointer) //should be address of pointer to original value
	fmt.Println("=====================")
	fmt.Println(&orignal_value)  //should be address of original value of 23 therefore be same value as single pointer?
	fmt.Println(&single_pointer) //should be address of pointer to original value so should be same value as double pointer
	fmt.Println(&double_pointer) //address of orig
	fmt.Println("======================================================")
	fmt.Println(**orig) //should be original value of 23
	fmt.Println(*orig)  //should be address of original value of 23
	fmt.Println(orig)   //should be address of pointer to original value
	fmt.Println("=====================")
	fmt.Println(&(**orig)) //should be address of original value of 23 therefore be same value as single pointer?
	fmt.Println(&*orig)    //should be address of pointer to original value so should be same value as double pointer
	fmt.Println(&orig)     //address of orig

}
