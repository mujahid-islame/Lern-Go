গো (Go) প্রোগ্রামিং ভাষায় **ফাংশন** (Function) হলো একটি খুব গুরুত্বপূর্ণ অংশ। এটি কোডকে পুনরায় ব্যবহারযোগ্য, সংগঠিত এবং পড়তে সহজ করে তোলে। নিচে গো ভাষায় ফাংশনের পূর্ণাঙ্গ ব্যাখ্যা বাংলায় দেওয়া হলো।

### ১. ফাংশন কী?
ফাংশন হলো একটি কোড ব্লক যা নির্দিষ্ট একটি কাজ করে। আপনি এটাকে একবার লিখে বিভিন্ন জায়গা থেকে বারবার কল (call) করতে পারেন। এতে কোডের পুনরাবৃত্তি কমে এবং প্রোগ্রাম পরিচালনা সহজ হয়।

### ২. ফাংশনের সাধারণ সিনট্যাক্স (Syntax)
```go
func functionName(parameter1 type, parameter2 type) returnType {
    // কোড লিখবেন
    return value // যদি রিটার্ন থাকে
}
```

- **func**: ফাংশন ডিক্লেয়ার করার কীওয়ার্ড।
- **functionName**: ফাংশনের নাম (যেকোনো বৈধ নাম)।
- **parameters**: ইনপুট যা ফাংশন গ্রহণ করে (ঐচ্ছিক)।
- **returnType**: ফাংশন কী ধরনের মান ফেরত দেবে (যেমন int, string)। যদি কিছু না ফেরত দেয় তাহলে খাল tesztি রাখা যায়।
- **return**: ফাংশন থেকে মান ফেরত দেওয়ার জন্য।

### ৩. সাধারণ উদাহরণ

#### উদাহরণ ১: প্যারামিটার ছাড়া, রিটার্ন ছাড়া ফাংশন
```go
package main
import "fmt"

func sayHello() {
    fmt.Println("হ্যালো, গো!")
}

func main() {
    sayHello()  // ফাংশন কল
    sayHello()  // আবার কল
}
```
আউটপুট:
```
হ্যালো, গো!
হ্যালো, গো!
```

#### উদাহরণ ২: প্যারামিটার সহ ফাংশন
```go
func add(a int, b int) int {
    return a + b
}

func main() {
    result := add(5, 3)
    fmt.Println("যোগফল:", result)  // যোগফল: 8
}
```

#### উদাহরণ ৩: একই টাইপের একাধিক প্যারামিটার (সংক্ষিপ্ত লেখা)
```go
func subtract(a, b int) int {  // a int, b int এর পরিবর্তে a, b int
    return a - b
}
```

#### উদাহরণ ৪: একাধিক রিটার্ন ভ্যালু (Go-এর বিশেষ ফিচার)
গো-তে একটি ফাংশন একাধিক মান রিটার্ন করতে পারে।
```go
func swap(x, y string) (string, string) {
    return y, x
}

func main() {
    a, b := swap("হ্যালো", "গো")
    fmt.Println(a, b)  // গো হ্যালো
}
```

#### উদাহরণ ৫: নেমড রিটার্ন (Named Return)
রিটার্ন ভ্যারিয়েবলগুলোকে আগে থেকে নাম দিয়ে ডিক্লেয়ার করা যায়।
```go
func divide(a, b float64) (result float64, err error) {
    if b == 0 {
        err = fmt.Errorf("ভাগ করা যাবে না শূন্য দিয়ে")
        return
    }
    result = a / b
    return  // খালি return দিলেও result আর err ফেরত যাবে
}
```

### ৪. ফাংশনের গুরুত্বপূর্ণ ফিচারসমূহ

- **ফাংশন ফার্স্ট-ক্লাস সিটিজেন**: গো-তে ফাংশনকে ভ্যারিয়েবলে সংরক্ষণ করা যায়, অন্য ফাংশনে প্যারামিটার হিসেবে পাস করা যায়।
  ```go
  func getAdder() func(int, int) int {
      return func(x, y int) int {
          return x + y
      }
  }

  func main() {
      adder := getAdder()
      fmt.Println(adder(5, 7))  // 12
  }
  ```

- **অ্যানোনিমাস ফাংশন (Anonymous Function)**: নাম ছাড়া ফাংশন।
  ```go
  func main() {
      func() {
          fmt.Println("আমি অ্যানোনিমাস ফাংশন!")
      }()  // তৎক্ষণাৎ কল
  }
  ```

- **Variadic Function**: যেকোনো সংখ্যক আর্গুমেন্ট নিতে পারে (... দিয়ে)।
  ```go
  func sum(numbers ...int) int {
      total := 0
      for _, num := range numbers {
          total += num
      }
      return total
  }

  func main() {
      fmt.Println(sum(1, 2, 3, 4, 5))  // 15
  }
  ```

- **Defer**: ফাংশন শেষ হওয়ার ঠিক আগে কিছু কোড চালানো।
  ```go
  func main() {
      defer fmt.Println("এটা শেষে প্রিন্ট হবে")
      fmt.Println("এটা আগে প্রিন্ট হবে")
  }
  ```

### ৫. সারাংশ
গো-তে ফাংশন খুবই শক্তিশালী এবং নমনীয়। এর মাধ্যমে আপনি ক্লিন, মডিউলার এবং দক্ষ কোড লিখতে পারবেন। শুরুতে সাধারণ ফাংশন দিয়ে শিখুন, তারপর অ্যানোনিমাস, ক্লোজার, variadic ইত্যাদি অ্যাডভান্সড টপিকে যান।

গো (Go) প্রোগ্রামিং ভাষায় ফাংশনের বিভিন্ন **প্রকার** বা **ধরন** রয়েছে। এগুলো মূলত ফাংশনের গঠন, ব্যবহার এবং ফিচারের উপর ভিত্তি করে ভাগ করা হয়। নিচে গো-তে ফাংশনের সব ধরনের বিস্তারিত ব্যাখ্যা বাংলায় দেওয়া হলো।

### ১. সাধারণ নামযুক্ত ফাংশন (Named Function)
এটি সবচেয়ে সাধারণ ফাংশন। এর একটি নির্দিষ্ট নাম থাকে এবং প্যাকেজের যেকোনো জায়গা থেকে কল করা যায়।

```go
func add(a int, b int) int {
    return a + b
}
```

### ২. অ্যানোনিমাস ফাংশন (Anonymous Function)
নাম ছাড়া ফাংশন। এগুলো সাধারণত তাৎক্ষণিক ব্যবহারের জন্য তৈরি করা হয় বা অন্য ফাংশনে প্যারামিটার হিসেবে পাস করা হয়।

```go
func main() {
    // অ্যানোনিমাস ফাংশন ডিক্লেয়ার করে তৎক্ষণাৎ কল
    func() {
        fmt.Println("আমি অ্যানোনিমাস ফাংশন!")
    }()

    // ভ্যারিয়েবলে সংরক্ষণ করে পরে কল
    greet := func(name string) {
        fmt.Println("হ্যালো,", name)
    }
    greet("রাহিম")
}
```

### ৩. ফাংশন লিটারাল বা ক্লোজার (Closure)
অ্যানোনিমাস ফাংশন যখন বাইরের স্কোপের ভ্যারিয়েবল অ্যাক্সেস করে, তখন তাকে ক্লোজার বলে। এটি গো-তে খুব শক্তিশালী ফিচার।

```go
func counter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

func main() {
    c := counter()
    fmt.Println(c()) // 1
    fmt.Println(c()) // 2
    fmt.Println(c()) // 3
}
```

### ৪. ভ্যারিয়াডিক ফাংশন (Variadic Function)
যেকোনো সংখ্যক আর্গুমেন্ট নিতে পারে। শেষ প্যারামিটারের আগে `...` ব্যবহার করতে হয়।

```go
func sum(numbers ...int) int {
    total := 0
    for _, n := range numbers {
        total += n
    }
    return total
}

func main() {
    fmt.Println(sum(1, 2, 3))        // 6
    fmt.Println(sum(10, 20))         // 30
    fmt.Println(sum())               // 0 (কোনো আর্গুমেন্ট ছাড়া)
}
```

### ৫. মাল্টিপল রিটার্ন ভ্যালু যুক্ত ফাংশন (Multiple Return Values)
গো-তে একটি ফাংশন একাধিক মান রিটার্ন করতে পারে। এটি গো-র অনন্য ফিচার।

```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("শূন্য দিয়ে ভাগ করা যায় না")
    }
    return a / b, nil
}
```

### ৬. নেমড রিটার্ন ভ্যালু যুক্ত ফাংশন (Named Return Values)
রিটার্ন ভ্যারিয়েবলগুলোকে আগে থেকে নাম দিয়ে ডিক্লেয়ার করা যায়। খালি `return` দিলেও সেগুলো ফেরত যায়।

```go
func rectProps(length, width float64) (area, perimeter float64) {
    area = length * width
    perimeter = 2 * (length + width)
    return // খালি return, কিন্তু area ও perimeter ফেরত যাবে
}
```

### ৭. মেথড (Method) – রিসিভার যুক্ত ফাংশন
ফাংশনের সাথে একটি টাইপ (struct বা অন্য টাইপ) যুক্ত থাকে। এটাকে মেথড বলে। মেথডও এক ধরনের ফাংশন।

```go
type Person struct {
    Name string
    Age  int
}

// Value receiver
func (p Person) greet() {
    fmt.Printf("হ্যালো, আমি %s\n", p.Name)
}

// Pointer receiver (মূল ভ্যালু পরিবর্তন করতে)
func (p *Person) birthday() {
    p.Age++
}
```

### ৮. হায়ার-অর্ডার ফাংশন (Higher-Order Function)
যে ফাংশন অন্য ফাংশনকে প্যারামিটার হিসেবে নেয় বা ফাংশন রিটার্ন করে। গো-তে ফাংশন ফার্স্ট-ক্লাস সিটিজেন বলে এটা সম্ভব।

```go
func apply(operation func(int, int) int, a, b int) int {
    return operation(a, b)
}

func main() {
    add := func(x, y int) int { return x + y }
    fmt.Println(apply(add, 5, 7)) // 12
}
```

### ৯. রিকার্সিভ ফাংশন (Recursive Function)
যে ফাংশন নিজেকে কল করে।

```go
func factorial(n int) int {
    if n == 0 {
        return 1
    }
    return n * factorial(n-1)
}
```

### ১০. ডিফার যুক্ত ফাংশন (Function with Defer)
`defer` কীওয়ার্ড ফাংশনের শেষে কোড চালানোর জন্য ব্যবহৃত হয় (যেমন রিসোর্স ক্লিনআপ)।

```go
func readFile() {
    f := openFile()
    defer f.Close() // ফাংশন শেষ হওয়ার আগে ফাইল বন্ধ হবে
    // অন্য কোড
}
```

### সারাংশ: গো-তে ফাংশনের প্রধান ধরনসমূহ
1. নামযুক্ত ফাংশন  
2. অ্যানোনিমাস ফাংশন  
3. ক্লোজার  
4. ভ্যারিয়াডিক ফাংশন  
5. মাল্টিপল রিটার্ন ফাংশন  
6. নেমড রিটার্ন ফাংশন  
7. মেথড (রিসিভার সহ ফাংশন)  
8. হায়ার-অর্ডার ফাংশন  
9. রিকার্সিভ ফাংশন  
10. ডিফার যুক্ত ফাংশন  

গো-তে ফাংশন খুবই নমনীয় এবং শক্তিশালী। এই বিভিন্ন ধরনের ফাংশন ব্যবহার করে আপনি পরিষ্কার, দক্ষ এবং মডিউলার কোড লিখতে পারবেন।

