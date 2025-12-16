**Go তে ভেরিয়েবল ডিক্লেয়ার/ডিফাইন করার মোট ৭ টি উপায় আছে:**

## ১. **সাধারণ `var` ডিক্লেয়ারেশন**
```go
var name string
name = "Go"
```

## ২. **একসাথে একাধিক ভেরিয়েবল (একই টাইপ)**
```go
var a, b int
a, b = 10, 20
```

## ৩. **`var` ডিক্লেয়ারেশন + ইনিশিয়ালাইজেশন**
```go
var name string = "Golang"
var age int = 10
```

## ৪. **টাইপ ইনফারেন্স সহ `var` (টাইপ না লিখে)**
```go
var name = "Go"        // কম্পাইলার string ধরবে
var age = 25           // কম্পাইলার int ধরবে
var price = 99.99      // কম্পাইলার float64 ধরবে
```

## ৫. **একসাথে একাধিক ভেরিয়েবল + ইনিশিয়ালাইজেশন**
```go
var x, y int = 10, 20
var a, b = 100, "Hello"
```

## ৬. **`var` ব্লক ব্যবহার করে**
```go
var (
    name   = "Alice"
    age    = 30
    salary float64
    active bool
)
```

## ৭. **শর্টহ্যান্ড ডিক্লেয়ারেশন (`:=`)**
```go
name := "Go"           // string
age := 25              // int
price := 99.99         // float64
x, y := 10, "Hello"    // একাধিক ভেরিয়েবল
```

---

## **সম্পূর্ণ উদাহরণ:**
```go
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
```

---

## **কোনটা কখন ব্যবহার করবেন?**

| পদ্ধতি | কখন ব্যবহার করবেন | উদাহরণ |
|--------|------------------|---------|
| `var name type` | যখন শুরুতে ভ্যালু জানা নেই | `var count int` |
| `var name = value` | টাইপ কম্পাইলার ধরুক | `var name = "Go"` |
| `var name type = value` | টাইপ স্পষ্ট করা প্রয়োজন | `var price float64 = 99.99` |
| `name := value` | ফাংশন ভিতরে (সবচেয়ে কমন) | `age := 25` |
| `var ( ... )` | গ্লোবাল বা গ্রুপিং | গ্রুপ ভেরিয়েবলের জন্য |

---

## **গুরুত্বপূর্ণ নোট:**
1. `:=` শুধু ফাংশন ভিতরে ব্যবহার করা যায়
2. গ্লোবাল ভেরিয়েবলের জন্য `var` ব্যবহার করতে হবে
3. ডিফল্টভাবে ভেরিয়েবলের টাইপ:
   - সংখ্যা → `0`
   - স্ট্রিং → `""` (খালি স্ট্রিং)
   - বুলিয়ান → `false`
4. **ভেরিয়েবল ডিক্লেয়ার করা মানেই ইউজ করতে হবে**, না হলে এরর দেবে

**সংক্ষেপে:** প্রধানত **৪ টি** বেসিক উপায়:
1. `var x type`
2. `var x = value`
3. `var x type = value`
4. `x := value`

বাকিগুলো এই ৪টিরই ভিন্নরূপ! 😊
