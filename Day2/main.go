package main

import (
	"fmt"
	"reflect"
)

func main() {
	// Numeric
	var age int = 25
	// var price float64 = 99.99
	// var isActive bool = true

	// String
	var name string = "Go"

	// Array
	var numbers [3]int = [3]int{1, 2, 3}

	// Slice
	var scores []int = []int{90, 85, 95}

	// Map
	var student map[string]string = map[string]string{
		"name": "Rahim",
		"city": "Dhaka",
	}

	// Struct
	type Person struct {
		Name string
		Age  int
	}
	var p Person = Person{"Karim", 30}

	fmt.Printf("Type of age: %T, Value: %v\n", age, age)
	fmt.Printf("Type of name: %T, Value: %v\n", name, name)
	fmt.Printf("Type of numbers: %T, Value: %v\n", numbers, numbers)
	fmt.Printf("Type of scores: %T, Value: %v\n", scores, scores)
	fmt.Printf("Type of student: %T, Value: %v\n", student, student)
	fmt.Printf("Type of p: %T, Value: %v\n", p, p)

	// Using reflect package
	fmt.Println("Using reflect:")
	fmt.Println("age type:", reflect.TypeOf(age))
	fmt.Println("name type:", reflect.TypeOf(name))
}
