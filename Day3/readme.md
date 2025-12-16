**Go তে অপারেটর (Operator) গুলো কয়েকটি ক্যাটাগরিতে ভাগ করা যায়:**

## ১. **গাণিতিক অপারেটর (Arithmetic Operators)**
```go
a := 10
b := 3

fmt.Println("+ :", a + b)  // যোগ: 13
fmt.Println("- :", a - b)  // বিয়োগ: 7
fmt.Println("* :", a * b)  // গুণ: 30
fmt.Println("/ :", a / b)  // ভাগ: 3 (integer division)
fmt.Println("% :", a % b)  // ভাগশেষ: 1

// Floating point division
x := 10.0
y := 3.0
fmt.Println("/ :", x / y)  // 3.3333333333333335

// Increment/Decrement
i := 5
i++      // i = i + 1 = 6
i--      // i = i - 1 = 5
```

## ২. **তুলনা অপারেটর (Comparison Operators)**
```go
a := 10
b := 20

fmt.Println(a == b)  // false (সমান)
fmt.Println(a != b)  // true  (অসমান)
fmt.Println(a < b)   // true  (ছোট)
fmt.Println(a > b)   // false (বড়)
fmt.Println(a <= b)  // true  (ছোট বা সমান)
fmt.Println(a >= b)  // false (বড় বা সমান)
```

## ৩. **লজিক্যাল অপারেটর (Logical Operators)**
```go
isStudent := true
hasJob := false

fmt.Println("AND :", isStudent && hasJob)    // false
fmt.Println("OR  :", isStudent || hasJob)    // true
fmt.Println("NOT :", !isStudent)             // false

// Complex condition
age := 25
fmt.Println("Age check:", age >= 18 && age <= 60)  // true
```

## ৪. **বিটওয়াইজ অপারেটর (Bitwise Operators)**
```go
a := 5    // binary: 0101
b := 3    // binary: 0011

fmt.Println("AND  :", a & b)   // 0101 & 0011 = 0001 (1)
fmt.Println("OR   :", a | b)   // 0101 | 0011 = 0111 (7)
fmt.Println("XOR  :", a ^ b)   // 0101 ^ 0011 = 0110 (6)
fmt.Println("Left Shift  :", a << 1)  // 0101 << 1 = 1010 (10)
fmt.Println("Right Shift :", a >> 1)  // 0101 >> 1 = 0010 (2)
fmt.Println("NOT  :", ^a)      // ^00000000000000000000000000000101 = -6
```

## ৫. **অ্যাসাইনমেন্ট অপারেটর (Assignment Operators)**
```go
x := 10

x += 5     // x = x + 5 = 15
x -= 3     // x = x - 3 = 12
x *= 2     // x = x * 2 = 24
x /= 4     // x = x / 4 = 6
x %= 4     // x = x % 4 = 2
x <<= 1    // x = x << 1 = 4
x >>= 1    // x = x >> 1 = 2
x &= 3     // x = x & 3
x |= 3     // x = x | 3
x ^= 3     // x = x ^ 3
```

## ৬. **অ্যাড্রেস/পয়েন্টার অপারেটর**
```go
x := 10
ptr := &x     // & = address of x
fmt.Println("Value:", x)        // 10
fmt.Println("Address:", ptr)    // 0xc0000180a8
fmt.Println("Dereference:", *ptr) // * = value at address = 10

*ptr = 20     // x becomes 20
fmt.Println("New x:", x)        // 20
```

## ৭. **টাইপ আসার্শন অপারেটর (Type Assertion)**
```go
var i interface{} = "Hello"

s := i.(string)      // type assertion
fmt.Println(s)       // Hello

s, ok := i.(string)  // safe type assertion
fmt.Println(s, ok)   // Hello true

n, ok := i.(int)     // safe type assertion
fmt.Println(n, ok)   // 0 false
```

## ৮. **চ্যানেল অপারেটর**
```go
ch := make(chan int, 2)

ch <- 10     // Send to channel
value := <-ch // Receive from channel
close(ch)    // Close channel
```

## ৯. **অন্যান্য বিশেষ অপারেটর**

### **স্ট্রিং কনক্যাটেনেশন**
```go
str1 := "Hello"
str2 := "World"
result := str1 + " " + str2  // "Hello World"
```

### **স্লাইস/ম্যাপ অপারেটর**
```go
// Slice
arr := []int{1, 2, 3}
slice := arr[1:3]  // [2, 3]

// Map
m := map[string]int{"a": 1, "b": 2}
val, exists := m["a"]  // 1, true
```

### **স্ট্রাক্ট ফিল্ড এক্সেস**
```go
type Person struct {
    Name string
    Age  int
}
p := Person{"Alice", 25}
fmt.Println(p.Name)  // Dot operator for struct field
```

---

## **সম্পূর্ণ উদাহরণ:**
```go
package main

import "fmt"

func main() {
    fmt.Println("=== Arithmetic Operators ===")
    a, b := 15, 4
    fmt.Printf("%d + %d = %d\n", a, b, a+b)
    fmt.Printf("%d - %d = %d\n", a, b, a-b)
    fmt.Printf("%d * %d = %d\n", a, b, a*b)
    fmt.Printf("%d / %d = %d\n", a, b, a/b)
    fmt.Printf("%d %% %d = %d\n", a, b, a%b)
    
    fmt.Println("\n=== Comparison Operators ===")
    fmt.Printf("%d == %d : %v\n", a, b, a == b)
    fmt.Printf("%d != %d : %v\n", a, b, a != b)
    fmt.Printf("%d > %d : %v\n", a, b, a > b)
    fmt.Printf("%d < %d : %v\n", a, b, a < b)
    
    fmt.Println("\n=== Logical Operators ===")
    x, y := true, false
    fmt.Printf("%v && %v : %v\n", x, y, x && y)
    fmt.Printf("%v || %v : %v\n", x, y, x || y)
    fmt.Printf("!%v : %v\n", x, !x)
    
    fmt.Println("\n=== Bitwise Operators ===")
    p, q := 5, 3
    fmt.Printf("%d & %d = %d\n", p, q, p&q)   // AND
    fmt.Printf("%d | %d = %d\n", p, q, p|q)   // OR
    fmt.Printf("%d ^ %d = %d\n", p, q, p^q)   // XOR
    fmt.Printf("%d << 1 = %d\n", p, p<<1)     // Left shift
    fmt.Printf("%d >> 1 = %d\n", p, p>>1)     // Right shift
    
    fmt.Println("\n=== Assignment Operators ===")
    n := 10
    n += 5
    fmt.Println("n += 5 :", n)  // 15
    n *= 2
    fmt.Println("n *= 2 :", n)  // 30
    
    fmt.Println("\n=== String Concatenation ===")
    s1 := "Hello"
    s2 := "Go"
    fmt.Println(s1 + " " + s2)
    
    fmt.Println("\n=== Pointer Operators ===")
    value := 42
    ptr := &value
    fmt.Println("Original:", value)
    fmt.Println("Pointer:", ptr)
    fmt.Println("Dereference:", *ptr)
    *ptr = 100
    fmt.Println("After change:", value)
}
```

**আউটপুট:**
```
=== Arithmetic Operators ===
15 + 4 = 19
15 - 4 = 11
15 * 4 = 60
15 / 4 = 3
15 % 4 = 3

=== Comparison Operators ===
15 == 4 : false
15 != 4 : true
15 > 4 : true
15 < 4 : false

=== Logical Operators ===
true && false : false
true || false : true
!true : false

=== Bitwise Operators ===
5 & 3 = 1
5 | 3 = 7
5 ^ 3 = 6
5 << 1 = 10
5 >> 1 = 2

=== Assignment Operators ===
n += 5 : 15
n *= 2 : 30

=== String Concatenation ===
Hello Go

=== Pointer Operators ===
Original: 42
Pointer: 0xc0000180a8
Dereference: 42
After change: 100
```

## **গুরুত্বপূর্ণ নোট:**
1. Go তে `++` এবং `--` শুধুমাত্র **পোস্টফিক্স** হিসাবে কাজ করে
   ```go
   i++  // সঠিক
   ++i  // ❌ ভুল (Go তে নেই)
   ```
2. `+` অপারেটর স্ট্রিং কনক্যাটেনেশনের জন্য ব্যবহার করা যায়
3. **অপারেটর প্রিসিডেন্স** (কোন অপারেটর আগে কাজ করবে):
   - `* / % << >> & &^`
   - `+ - | ^`
   - `== != < <= > >=`
   - `&&`
   - `||`
4. ব্যবহার করতে চাইলে বন্ধনী `()` ব্যবহার করুন:
   ```go
   result := (a + b) * c  // প্রথমে যোগ, পরে গুণ
   ```

Go তে অপারেটরগুলো বেশ straightforward এবং C/C++/Java এর মতোই! 😊