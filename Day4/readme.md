**Go তে ব্রাঞ্চিং স্টেটমেন্ট (Branching Statements) - শর্তসাপেক্ষ কোড এক্সিকিউশন**

Go তে প্রধানত ৪ টি ব্রাঞ্চিং স্টেটমেন্ট আছে:
1. **if-else**
2. **switch**
3. **select** (চ্যানেলের জন্য)
4. **goto**

---

## ১. **if-else স্টেটমেন্ট**

### **সাধারণ if-else:**
```go
package main

import "fmt"

func main() {
    age := 18
    
    if age >= 18 {
        fmt.Println("You can vote")
    } else {
        fmt.Println("You cannot vote")
    }
}
```

### **if-else if-else:**
```go
func main() {
    score := 85
    
    if score >= 90 {
        fmt.Println("Grade: A")
    } else if score >= 80 {
        fmt.Println("Grade: B")
    } else if score >= 70 {
        fmt.Println("Grade: C")
    } else if score >= 60 {
        fmt.Println("Grade: D")
    } else {
        fmt.Println("Grade: F")
    }
}
```

### **if-এর সাথে শর্ট স্টেটমেন্ট:**
```go
func main() {
    // ডাটা চেকসহ ভ্যারিয়েবল ইনিশিয়ালাইজ
    if num := 10; num%2 == 0 {
        fmt.Println(num, "is even")
    } else {
        fmt.Println(num, "is odd")
    }
    
    // num শুধু if ব্লকের ভিতরে available
    // fmt.Println(num) // ❌ Error: num undefined
}
```

### **নেস্টেড if:**
```go
func main() {
    age := 25
    hasID := true
    
    if age >= 18 {
        if hasID {
            fmt.Println("You can enter the club")
        } else {
            fmt.Println("Need ID proof")
        }
    } else {
        fmt.Println("Too young to enter")
    }
}
```

---

## ২. **switch স্টেটমেন্ট**

### **সাধারণ switch:**
```go
func main() {
    day := 3
    
    switch day {
    case 1:
        fmt.Println("Saturday")
    case 2:
        fmt.Println("Sunday")
    case 3:
        fmt.Println("Monday")
    case 4:
        fmt.Println("Tuesday")
    case 5:
        fmt.Println("Wednesday")
    case 6:
        fmt.Println("Thursday")
    case 7:
        fmt.Println("Friday")
    default:
        fmt.Println("Invalid day")
    }
}
```

### **মাল্টিপল কেস:**
```go
func main() {
    month := "Feb"
    
    switch month {
    case "Jan", "Feb", "Mar":
        fmt.Println("Winter")
    case "Apr", "May", "Jun":
        fmt.Println("Summer")
    case "Jul", "Aug", "Sep":
        fmt.Println("Monsoon")
    case "Oct", "Nov", "Dec":
        fmt.Println("Autumn")
    default:
        fmt.Println("Invalid month")
    }
}
```

### **Expression-less switch (if-else alternative):**
```go
func main() {
    score := 85
    
    switch {
    case score >= 90:
        fmt.Println("Excellent")
    case score >= 80:
        fmt.Println("Very Good")
    case score >= 70:
        fmt.Println("Good")
    case score >= 60:
        fmt.Println("Average")
    default:
        fmt.Println("Need Improvement")
    }
}
```

### **switch-এর সাথে শর্ট স্টেটমেন্ট:**
```go
func main() {
    switch num := 25; {
    case num < 0:
        fmt.Println("Negative")
    case num == 0:
        fmt.Println("Zero")
    case num > 0:
        fmt.Println("Positive")
    }
}
```

### **Fallthrough (নিচের কেসগুলোও এক্সিকিউট করবে):**
```go
func main() {
    num := 2
    
    switch num {
    case 1:
        fmt.Println("One")
        fallthrough
    case 2:
        fmt.Println("Two")
        fallthrough
    case 3:
        fmt.Println("Three")
    default:
        fmt.Println("Other number")
    }
    // Output:
    // Two
    // Three
}
```

### **Type switch:**
```go
func checkType(x interface{}) {
    switch x.(type) {
    case int:
        fmt.Println("Integer")
    case float64:
        fmt.Println("Float")
    case string:
        fmt.Println("String")
    case bool:
        fmt.Println("Boolean")
    default:
        fmt.Println("Unknown type")
    }
}

func main() {
    checkType(42)          // Integer
    checkType(3.14)        // Float
    checkType("Hello")     // String
    checkType(true)        // Boolean
}
```

---

## ৩. **select স্টেটমেন্ট (চ্যানেলের জন্য)**

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    ch1 := make(chan string)
    ch2 := make(chan string)
    
    go func() {
        time.Sleep(2 * time.Second)
        ch1 <- "from channel 1"
    }()
    
    go func() {
        time.Sleep(1 * time.Second)
        ch2 <- "from channel 2"
    }()
    
    // select ব্যবহার করে প্রথম যে চ্যানেল রেডি হবে সেটা নিবে
    select {
    case msg1 := <-ch1:
        fmt.Println(msg1)
    case msg2 := <-ch2:
        fmt.Println(msg2)
    case <-time.After(3 * time.Second):
        fmt.Println("timeout")
    }
}
```

### **select with default:**
```go
func main() {
    ch := make(chan string)
    
    select {
    case msg := <-ch:
        fmt.Println(msg)
    default:
        fmt.Println("No message received")
    }
    // Output: No message received
}
```

---

## ৪. **goto স্টেটমেন্ট**

```go
func main() {
    i := 0
    
start: // লেবেল
    if i < 5 {
        fmt.Println(i)
        i++
        goto start // start লেবেলে যাবে
    }
    
    // নেস্টেড লুপ থেকে বের হওয়ার জন্য
    for i := 0; i < 3; i++ {
        for j := 0; j < 3; j++ {
            if i == 1 && j == 1 {
                goto exit
            }
            fmt.Printf("i=%d, j=%d\n", i, j)
        }
    }
    
exit:
    fmt.Println("Exited from nested loops")
}
```

---

## **সম্পূর্ণ উদাহরণ:**
```go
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
```

**আউটপুট:**
```
=== if-else Examples ===
Adult
It's pleasant

=== switch Examples ===
Weekday
Grade: B

=== Type Switch ===
Integer: 42

=== Fallthrough Example ===
Two, Three
```

---

## **গুরুত্বপূর্ণ পয়েন্টস:**

### **if-এর বিশেষত্ব:**
- if-এর ভিতরে ভ্যারিয়েবল ডিক্লেয়ার করা যায়
- else if ব্যবহার করা যায়
- বন্ধনী `{}` বাধ্যতামূলক

### **switch-এর বিশেষত্ব:**
- ডিফল্টভাবে `break` থাকে (অন্যান্য ভাষার মত না)
- `fallthrough` দিয়ে নিচের কেসগুলো এক্সিকিউট করা যায়
- এক্সপ্রেশন ছাড়াও ব্যবহার করা যায়
- টাইপ চেকের জন্য ব্যবহার করা যায়

### **select-এর ব্যবহার:**
- শুধুমাত্র চ্যানেল অপারেশনের জন্য
- একাধিক চ্যানেল থেকে যেটা প্রথমে রেডি হয় সেটা নেয়
- timeout ইমপ্লিমেন্ট করতে পারে

### **goto:**
- খুব কম ব্যবহার করা হয়
- কোড পড়া কঠিন করে
- লুপ থেকে ব্রেক করার জন্য ব্যবহার করা যায়

### **Best Practices:**
1. `if` ব্যবহার করবেন যখন ২-৩ টা কন্ডিশন থাকে
2. `switch` ব্যবহার করবেন যখন অনেকগুলো কেস থাকে
3. `select` শুধুমাত্র চ্যানেলের জন্য ব্যবহার করবেন
4. `goto` এড়িয়ে চলার চেষ্টা করবেন

Go তে ব্রাঞ্চিং বেশ পড়া এবং লিখা সহজ! 😊