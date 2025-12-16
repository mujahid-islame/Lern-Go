package main

import "fmt"

func main() {
	fmt.Println("=== if-else Examples ===")

	// Example 1: Basic if-else
	age := 20
	if age >= 18 {
		fmt.Println("Adult")
	} else {
		fmt.Println("Minor")
	}

	// Example 2: if with short statement
	if temperature := 25; temperature > 30 {
		fmt.Println("It's hot")
	} else if temperature > 20 {
		fmt.Println("It's pleasant")
	} else {
		fmt.Println("It's cold")
	}

	fmt.Println("\n=== switch Examples ===")

	// Example 3: switch with expression
	day := "Monday"
	switch day {
	case "Saturday", "Sunday":
		fmt.Println("Weekend")
	case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
		fmt.Println("Weekday")
	default:
		fmt.Println("Invalid day")
	}

	// Example 4: switch without expression
	score := 75
	switch {
	case score >= 80:
		fmt.Println("Grade: A")
	case score >= 70:
		fmt.Println("Grade: B")
	case score >= 60:
		fmt.Println("Grade: C")
	default:
		fmt.Println("Grade: F")
	}

	fmt.Println("\n=== Type Switch ===")

	// Example 5: Type assertion with switch
	var value interface{} = 42

	switch v := value.(type) {
	case int:
		fmt.Printf("Integer: %d\n", v)
	case float64:
		fmt.Printf("Float: %f\n", v)
	case string:
		fmt.Printf("String: %s\n", v)
	default:
		fmt.Println("Unknown type")
	}

	fmt.Println("\n=== Fallthrough Example ===")

	// Example 6: fallthrough
	num := 2
	switch num {
	case 1:
		fmt.Print("One, ")
		fallthrough
	case 2:
		fmt.Print("Two, ")
		fallthrough
	case 3:
		fmt.Print("Three")
	}
	fmt.Println()
}
