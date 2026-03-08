package main

import "fmt"

func main() {
	fmt.Println("Collection")
	//Arrays
	//arrays are contigous set of memory addresses
	var arr [5]int
	for i := 0; i < len(arr); i++ {
		arr[i] = 2 * i
	}
	arr_copy := arr //not referenced based...values copied and set to mem add of arr_copy from arr
	fmt.Println(arr)
	fmt.Println(arr_copy)
	arr_copy[3] = 3
	fmt.Println(arr_copy)

	arr_hardset := [3]int{1, 2, 3}
	arr_hardset[0] = 0
	fmt.Println(arr_hardset)

	for i, v := range arr_hardset {
		arr_hardset[i] = v * 2
	}
	fmt.Println(arr_hardset)

	//Slices
	//underneath the hood slices are structs with 3 properties (ptr, len, cap)

	arr_for_slice := [5]int{1, 2, 3, 4, 5}
	slice := arr_for_slice[1:4] //slice points to [2,3,4] in arr_for_slice
	fmt.Println(slice)
	slice[0] = 1
	fmt.Println(arr_for_slice)
	slice = append(slice, 100)
	fmt.Println(arr_for_slice)
	fmt.Println(slice)
	slice = append(slice, 1000)
	fmt.Println(arr_for_slice)
	fmt.Println(slice)
	/*
		slices have underlying arrays and if underlying array cannot hold anymore values the slice creates a new underlying array with higher cap
	*/
	slice_make := make([]int, 10)
	//make() is a go built-in function that allows us to create slices and maps and provides default values too!
	//new() does similar to make() however doesnt fill in with default values
	fmt.Println(slice_make)
	slice_make = append(slice_make, 10)
	fmt.Println(slice_make)

	rand_slice := []string{"hello", "world", "how", "are", "you"}
	fmt.Println("Before no_ptr()", rand_slice)
	no_ptr(rand_slice)
	fmt.Println("After no_ptr()", rand_slice)

	rand_slice_ints := make([]int, 5, 10) //no capacity specified so cap is equal to len
	for i := 0; i < len(rand_slice_ints); i++ {
		rand_slice_ints[i] = 3 * i
	}
	fmt.Println(rand_slice_ints, len(rand_slice_ints), cap(rand_slice_ints))
	no_ptr_append(rand_slice_ints)
	fmt.Println(rand_slice_ints, len(rand_slice_ints), cap(rand_slice_ints))

	/*
		syntax map creation: var_name := make(map[key_datatype]value_datatype)
		e.g.
		make(map[string]int) //allocates and initalizes the map

		slice descriptor -> 1. pointer to underlying array 2. length, 3. capacity
		map descriptor -> 1. pointer to underlying hash table 2. length 3. internal data...

		rand_val := m['key']
		in golang the lookup operation naturally returns 2 values (value itself, true/false whether key found)

		val,ok := m['key']
		if ok is true --> key exists and v has actual value of 'key'
		if ok is false --> key does not exist and v has DEFAULT value for 'key' data type (int->0, string->"", etc)

	*/
	//MAPS
	//initalizing empty map
	m := make(map[string]int) //empty map
	fmt.Println(m)
	//initalizing map with values
	ma := map[string]int{
		"x": 10,
		"y": 20,
	}

	fmt.Println(ma)

	ma_dup := ma
	ma_dup["x"] = 3
	fmt.Println(ma_dup)
	fmt.Println(ma)
	//ABOVE CODE: both ma and ma_dup will point to the same underlying hash table therefore changes made from either will affect the other
	ages := map[string]int{
		"julio": 23,
		"ivan":  13,
		"arely": 22,
		"viri":  12,
	}

	for name, age := range ages {
		fmt.Println("Printing names and ages--->", name, age)
	}
	for name := range ages {
		fmt.Println("Printing only names--->", name)
	}
	for _, age := range ages {
		fmt.Println("Printing only ages --->", age)
	}

	v, ok := ages["polar"]
	fmt.Println(v, ok) //returns default value 0 and ok was set to false because 'polar' doesn't exist in ages map

}

/*
slices are reference types (struct is passed to slice argument so orig. slice can be affected)
arrays are value types (array values are copied; orig. array is not affected unless  passed as a pointer to arr)
passing slice to function:
slice descriptor (slice struct) is passed including ptr to underlying array...any modifications made in function will affect orig. array
local scope (in function) and outer scope (outside function) both would share same slice underlying array (via ptr.)
local scope (in function) will have its OWN len and cap fields!!!

*/
func no_ptr(slice []string) {
	slice[0] = "no_ptr() modification"
	fmt.Println("first element (within no_ptr() is)", slice[0])
}

func no_ptr_append(slice []int) {
	slice = append(slice, 10)
	fmt.Println(slice, len(slice), cap(slice))

}
