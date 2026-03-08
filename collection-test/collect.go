package main

import "fmt"

func main() {
	fmt.Println("Collections")
	//Arrays
	var a [3]int
	b := a //values inside a COPIED and PASTED to memory location of b
	strings := [3]string{"one", "two", "three"}
	fmt.Println(strings)
	fmt.Println(a, b)

	//Array Traversals
	for i := 0; i < len(a); i++ {
		fmt.Println("Index", i, a[i])
	}

	c := [3]int{7, 8, 19}
	for index, value := range c {
		fmt.Printf("Index %d: Value: %d\n", index, value)
	}

	//Slices
	nums := []int{1, 2, 3}
	fmt.Println(nums)

	var reg_arr [10]int
	for i := 0; i < len(reg_arr); i++ {
		reg_arr[i] = i * 2
	}
	fmt.Println(reg_arr)

	nums2 := reg_arr[:len(reg_arr)-1]
	fmt.Println(nums2, len(nums2), cap(nums2))

	nums2 = append(nums2, 8)
	fmt.Println(reg_arr)
	fmt.Println(nums2)

	fmt.Println("=================")

	money := [5]int{10, 20, 30, 40, 50}
	fmt.Println("Money array", money)
	fmt.Printf("Before exceeding: %p\n", &money[0])
	slice_make := make([]int, 3) //0,0,0
	slice_money := money[1:3]    //20,30
	fmt.Println(slice_make, slice_money)
	slice_make = append(slice_make, 10)
	fmt.Println(slice_make, slice_money)
	slice_money = append(slice_money, 1000)
	fmt.Println(slice_make, slice_money)
	fmt.Println("Money array", money)
	slice_money = append(slice_money, 2000)
	fmt.Println("Money array", money)
	slice_money = append(slice_money, 3000)
	fmt.Println("Money array", money)
	fmt.Println(slice_money)

	fmt.Printf("After exceeding: %p\n", &money[0])

}

/*
var a [3]int -> read as "a is array that holds 3 values of type int"
IMPORTANT: arrays are value type
ARRAY DECLARATIONS
1: var var_name [length]type
2: var_name = [length]type {..values..}

ARRAY TRAVERSALS
1: normal for loop w/ length (len(arr))
2: range keyword (returns index and value; very similar to enumerate()

SLICES
IMPORTANT: slices ARE NOT arrays they are a small struct internally
type slice struct {
	pointer *array
	length int
	capacity int
}

slice is a "mirror window" into an array
any change that happens through the slice shows up in the array, just like a reflection in a mirror
WHEN IT CAN AFFECT ARRAY-> if slice is taking from already created array
WHEN IT CANNOT AFFECT ARRAY -> if slice was creating using make() meaning array doesnt have owner only slice can use
Rules of thumb for slices
1. slices are lightweight structs pointing to arrays
2. slices mirror arrays until append exceeds capacity
3. slice literal/make -> own array
4. Append beyond capacity-> new array -> pointer changes -> mirror broken
5. len(slice) <= cap(s): slice can grow within existing array

*/
