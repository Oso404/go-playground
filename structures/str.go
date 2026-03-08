package main

import "fmt"

/*
structs allow us to group fields of different types
structs are value types!! (assigning a struct will copy values!)

Creating a struct
type struct_name struct{
	field_1 type
	field_2 type
	...
}

*/

type Address struct {
	city string
	zip  string
}

type User struct {
	Name    string
	Age     int
	address Address
}

func main() {
	//creating struct instance
	var julio User
	julio.Name = "Julio"
	julio.Age = 23
	julio.address = Address{
		city: "Dorchester",
		zip:  "01205",
	}
	//inline struct
	julio_inline := User{
		Name: "Julio",
		Age:  23,
		address: Address{
			city: "Passaic",
			zip:  "07055",
		},
	}
	fmt.Println(julio)        //from instance
	fmt.Println(julio_inline) //from inline

	var empty_user User
	fmt.Println(empty_user) //struct with no defined fields will have default values for each type

	julio_copy := julio_inline
	fmt.Println(julio_copy)
	julio_copy.Name = "JR"
	fmt.Println(julio_copy)
	fmt.Println(julio_inline) //julio_inline isnt affected because structs are pass by value, in other words julio_inline struct COPIED into new address for julio_copy
	fmt.Println("Before modify_no_ptr", julio)
	modify_no_ptr(julio)
	fmt.Println("After modify_no_ptr", julio)
	modify_w_ptr(&julio)
	fmt.Println("After modify_w_ptr", julio)

}

func modify_no_ptr(name User) {
	name.Name = "New Name"
}
func modify_w_ptr(name *User) {
	(*name).Name = "New Name"
}
