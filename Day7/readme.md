### গো (Go) প্রোগ্রামিং-এ Struct: কাস্টম ডাটা টাইপের পূর্ণাঙ্গ ব্যাখ্যা

গো ভাষায় **struct** হলো সবচেয়ে গুরুত্বপূর্ণ কাস্টম ডাটা টাইপ। এর মাধ্যমে আপনি একাধিক ভিন্ন ধরনের ডাটা (যেমন string, int, float ইত্যাদি) একসাথে গ্রুপ করে একটি নতুন টাইপ তৈরি করতে পারেন। এটি অন্য ভাষায় যাকে **class** বা **record** বলা হয়, তার মতো কাজ করে, কিন্তু গো-তে struct-এ মেথড থাকতে পারে (receiver দিয়ে), তবে inheritance নেই।

#### struct কী?
- struct হলো একটি **composite data type**।
- এটি এক বা একাধিক **field** (ফিল্ড) নিয়ে গঠিত।
- প্রতিটি ফিল্ডের নাম এবং টাইপ থাকে।

#### struct ডিক্লেয়ার করার উপায়
```go
type Person struct {
    Name    string
    Age     int
    Email   string
    Salary  float64
}
```
- `type` কীওয়ার্ড দিয়ে নতুন টাইপ তৈরি করা হয়।
- `Person` হলো নতুন কাস্টম টাইপের নাম।
- ভিতরে ফিল্ডগুলো লেখা হয়, প্রতিটি ফিল্ডের নাম এবং টাইপ।

#### struct ভ্যারিয়েবল তৈরি করা (Instantiation)
দুইভাবে struct-এর ইন্সট্যান্স (অবজেক্ট) তৈরি করা যায়:

1. **Zero value দিয়ে** (সব ফিল্ড ডিফল্ট ভ্যালুতে সেট হয়)
```go
var p Person
p.Name = "রহিম"
p.Age = 25
```

2. **Literal দিয়ে সরাসরি ভ্যালু দেয়া**
```go
p := Person{
    Name:   "করিম",
    Age:    30,
    Email:  "karim@example.com",
    Salary: 50000.50,
}
```
অথবা ফিল্ডের ক্রম অনুসারে (নাম ছাড়া):
```go
p := Person{"আলী", 28, "ali@gmail.com", 45000}
```

#### struct-এর ফিল্ড অ্যাক্সেস করা
ডট (.) অপারেটর দিয়ে:
```go
fmt.Println(p.Name)  // করিম
p.Age += 1           // বয়স বাড়ানো
```

#### সম্পূর্ণ উদাহরণ প্রোগ্রাম
```go
package main

import "fmt"

type Person struct {
    Name   string
    Age    int
    Email  string
    Salary float64
}

func main() {
    // উপায় ১: খালি struct তৈরি করে পরে ভ্যালু দেয়া
    var p1 Person
    p1.Name = "আব্দুল্লাহ"
    p1.Age = 35
    p1.Email = "abdullah@example.com"
    p1.Salary = 60000

    // উপায় ২: literal দিয়ে
    p2 := Person{
        Name:   "ফাতেমা",
        Age:    28,
        Email:  "fatema@gmail.com",
        Salary: 55000.75,
    }

    // প্রিন্ট করা
    fmt.Printf("নাম: %s, বয়স: %d, ইমেইল: %s, বেতন: %.2f\n", 
        p1.Name, p1.Age, p1.Email, p1.Salary)
    
    fmt.Printf("নাম: %s, বয়স: %d, ইমেইল: %s, বেতন: %.2f\n", 
        p2.Name, p2.Age, p2.Email, p2.Salary)
}
```

#### Nested Struct (struct ভিতরে struct)
```go
type Address struct {
    City    string
    Country string
}

type Employee struct {
    Name    string
    Age     int
    Addr    Address   // nested struct
}

func main() {
    emp := Employee{
        Name: "সোহেল",
        Age:  32,
        Addr: Address{
            City:    "ঢাকা",
            Country: "বাংলাদেশ",
        },
    }
    
    fmt.Println(emp.Addr.City) // ঢাকা
}
```

#### Pointer to Struct (struct-এর পয়েন্টার)
বড় struct-এর ক্ষেত্রে কপি না করে পয়েন্টার ব্যবহার করা ভালো।
```go
p := &Person{  // & দিয়ে পয়েন্টার
    Name: "জাহিদ",
    Age:  40,
}

fmt.Println((*p).Name) // জাহিদ (ডিরেফারেন্স করে)
fmt.Println(p.Name)    // গো অটোম্যাটিক ডিরেফারেন্স করে, এটাও কাজ করে
```

#### Anonymous Struct (নামহীন struct)
যদি শুধু একবার ব্যবহার করতে হয়:
```go
student := struct {
    Name  string
    Roll  int
}{
    Name: "রাকিব",
    Roll: 101,
}
```

#### Struct-এ মেথড যোগ করা (Method with Receiver)
গো-তে struct-এ মেথড যোগ করা যায় receiver দিয়ে।
```go
func (p Person) PrintInfo() {
    fmt.Printf("নাম: %s, বয়স: %d\n", p.Name, p.Age)
}

func (p *Person) IncreaseAge() {  // পয়েন্টার রিসিভার দিয়ে মডিফাই করা
    p.Age++
}

func main() {
    p := Person{"মাহি", 22}
    p.PrintInfo()     // নাম: মাহি, বয়স: 22
    p.IncreaseAge()
    p.PrintInfo()     // নাম: মাহি, বয়স: 23
}
```

#### Exported vs Unexported Fields
- ফিল্ডের নাম যদি বড় হাতের অক্ষর দিয়ে শুরু হয় (যেমন `Name`), তাহলে অন্য প্যাকেজ থেকে অ্যাক্সেস করা যায় (exported)।
- ছোট হাতের দিয়ে শুরু হলে (যেমন `name`) শুধু একই প্যাকেজে ব্যবহার যায়।

#### কেন struct ব্যবহার করবেন?
- রিয়েল-ওয়ার্ল্ড ডাটা মডেল করতে (Person, Book, Car ইত্যাদি)।
- JSON, database record ইত্যাদির সাথে ম্যাপ করতে সহজ।
- কোডকে সংগঠিত ও পড়তে সুবিধাজনক করে।

struct হলো গো প্রোগ্রামিং-এর মূল ভিত্তি। এটি ভালোভাবে শিখে নিলে interface, JSON handling, database interaction ইত্যাদি সহজ হয়ে যাবে। প্র্যাকটিস করুন বিভিন্ন ধরনের struct তৈরি করে এবং মেথড যোগ করে। 