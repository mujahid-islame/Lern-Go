package main

import "fmt"

func main() {
	// উপায় ১: সাধারণ var
	var firstName string
	firstName = "John"

	// উপায় ২: একাধিক ভেরিয়েবল
	var a, b int
	a, b = 5, 10

	// উপায় ৩: var + টাইপ + ভ্যালু
	var lastName string = "Doe"

	// উপায় ৪: টাইপ ইনফারেন্স
	var country = "Bangladesh"
	var score = 95.5

	// উপায় ৫: একাধিক ভেরিয়েবল + ইনিশিয়ালাইজেশন
	var x, y = 100, 200
	var id, name = 101, "Rahim"

	// উপায় ৬: var ব্লক
	var (
		age    = 25
		height = 5.8
		isMale bool
	)

	// উপায় ৭: শর্টহ্যান্ড (সবচেয়ে কমন)
	email := "test@example.com"
	phone := "01712345678"
	p, q := true, 3.14

	fmt.Println("All variables:", firstName, lastName, country, score,
		email, phone, p, q)
	fmt.Println("Multiple:", a, b, x, y, id, name)
	fmt.Println("Block vars:", age, height, isMale)
}
