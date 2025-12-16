**Go তে ডেটা টাইপ দুই প্রকার:**
1. **Basic/Built-in Types** (মৌলিক টাইপ)
2. **Composite Types** (যৌগিক টাইপ)

## ১. **মৌলিক টাইপ (Basic Types)**

### **ক. সংখ্যা (Numeric Types)**

#### **পূর্ণসংখ্যা (Integer):**
```go
var a int     // 32-bit বা 64-bit (মেশিন অনুযায়ী)
var b int8    // -128 to 127
var c int16   // -32768 to 32767
var d int32   // -2147483648 to 2147483647 (rune-এর সাইনোনিম)
var e int64   // -9223372036854775808 to 9223372036854775807

var f uint    // unsigned (শুধু ০ থেকে +)
var g uint8   // 0 to 255 (byte-এর সাইনোনিম)
var h uint16  // 0 to 65535
var i uint32  // 0 to 4294967295
var j uint64  // 0 to 18446744073709551615
```

#### **দশমিক/ভগ্নাংশ (Floating-point):**
```go
var x float32    // 32-bit floating point
var y float64    // 64-bit floating point (ডিফল্ট)
var price = 99.99 // float64 হবে
```

#### **জটিল সংখ্যা (Complex):**
```go
var c1 complex64   // float32 real + float32 imaginary
var c2 complex128  // float64 real + float64 imaginary
```

### **খ. বুলিয়ান (Boolean):**
```go
var isTrue bool = true
var isFalse = false
var result bool
```

### **গ. স্ট্রিং (String):**
```go
var name string = "Go"
var msg = "Hello বাংলাদেশ"
var multiline = `এই স্ট্রিং 
একাধিক লাইনে 
লিখা যায়`
```

### **ঘ. বিশেষ টাইপ:**
```go
var b byte = 'A'    // uint8-এর alias
var r rune = 'ব'    // int32-এর alias, Unicode character
```

---

## ২. **যৌগিক টাইপ (Composite Types)**

### **ক. অ্যারে (Array) - নির্দিষ্ট সাইজ**
```go
var numbers [5]int           // 5 টি integer
var names [3]string = [3]string{"A", "B", "C"}
var nums = [...]int{1, 2, 3} // কম্পাইলার সাইজ ধরবে (3)
```

### **খ. স্লাইস (Slice) - ডাইনামিক অ্যারে**
```go
var scores []int                    // nil slice
var marks = []int{90, 85, 95}       // slice with values
var names = make([]string, 0, 10)   // length=0, capacity=10
```

### **গ. ম্যাপ (Map) - key-value pairs**
```go
var ages map[string]int             // nil map
var student = map[string]int{
    "Rahim": 25,
    "Karim": 30,
}
var prices = make(map[string]float64)
```

### **ঘ. স্ট্রাক্ট (Struct) - কাস্টম ডেটা টাইপ**
```go
type Person struct {
    Name string
    Age  int
    City string
}

var p1 Person
p1.Name = "Alice"
p1.Age = 25

p2 := Person{"Bob", 30, "Dhaka"}
p3 := Person{Name: "Charlie", Age: 35}
```

### **ঙ. পয়েন্টার (Pointer)**
```go
var x int = 10
var ptr *int = &x  // ptr points to x
*ptr = 20         // x becomes 20
```

### **চ. ফাংশন টাইপ**
```go
var add func(int, int) int
add = func(a, b int) int {
    return a + b
}
result := add(5, 3)  // 8
```

### **ছ. ইন্টারফেস (Interface)**
```go
type Shape interface {
    Area() float64
    Perimeter() float64
}
```

### **জ. চ্যানেল (Channel) - goroutine কমিউনিকেশন**
```go
var ch chan int          // bidirectional channel
var sendCh chan<- int    // send-only channel  
var recvCh <-chan int    // receive-only channel
```

---

## **টাইপ চেক ও কনভার্শন**

### **টাইপ চেক:**
```go
var x interface{} = "Hello"
s, ok := x.(string)  // type assertion
if ok {
    fmt.Println("It's a string:", s)
}
```

### **টাইপ কনভার্শন:**
```go
var i int = 42
var f float64 = float64(i)  // explicit conversion
var u uint = uint(f)

// সংখ্যা থেকে স্ট্রিং
str := strconv.Itoa(123)  // "123"

// স্ট্রিং থেকে সংখ্যা
num, err := strconv.Atoi("456")
```

---

## **ডিফল্ট ভ্যালু (Zero Values)**

| টাইপ | ডিফল্ট ভ্যালু |
|------|----------------|
| `int`, `float` | `0` |
| `bool` | `false` |
| `string` | `""` (empty string) |
| `pointer`, `slice`, `map`, `channel`, `interface`, `function` | `nil` |

```go
var a int        // 0
var b float64    // 0.0
var c bool       // false
var d string     // ""
var e []int      // nil
var f *int       // nil
```

---

## **টাইপ সাইনোনিম (Type Aliases)**
```go
type ID int           // ID is a new type based on int
type Name string      // Name is a new type based on string

var userID ID = 101
var userName Name = "Alice"
```

---

## **সম্পূর্ণ উদাহরণ:**
```go
package main

import (
    "fmt"
    "reflect"
)

func main() {
    // Numeric
    var age int = 25
    var price float64 = 99.99
    var isActive bool = true
    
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
```

**আউটপুট:**
```
Type of age: int, Value: 25
Type of name: string, Value: Go
Type of numbers: [3]int, Value: [1 2 3]
Type of scores: []int, Value: [90 85 95]
Type of student: map[string]string, Value: map[city:Dhaka name:Rahim]
Type of p: main.Person, Value: {Karim 30}
```

**সংক্ষেপে:** Go একটি **Strongly Typed** ভাষা, প্রতিটি ভেরিয়েবলের টাইপ কম্পাইল টাইমে জানা প্রয়োজন! 😊