**Go (Golang) প্রোগ্রামিং ল্যাঙ্গুয়েজে "type" কীওয়ার্ডের পূর্ণাঙ্গ ব্যাখ্যা**

Go ভাষায় **"type"** একটি অত্যন্ত গুরুত্বপূর্ণ **কীওয়ার্ড** (reserved keyword)। এটি ব্যবহার করে আমরা **নতুন টাইপ ডিক্লেয়ার** করতে পারি। Go-তে টাইপ সিস্টেম খুবই শক্তিশালী এবং স্ট্যাটিক, তাই "type" কীওয়ার্ড দিয়ে কাস্টম টাইপ তৈরি করে কোডকে আরও পড়তে সহজ, নিরাপদ এবং রক্ষণাবেক্ষণযোগ্য করা যায়।

### "type" কীওয়ার্ডের মূল উদ্দেশ্য
"type" দিয়ে দুই ধরনের কাজ করা যায়:
1. **নতুন নামযুক্ত টাইপ (Named Type) তৈরি করা** – এটি একটি সম্পূর্ণ নতুন টাইপ হিসেবে বিবেচিত হয় (যদিও এর আন্ডারলাইং টাইপ একই হতে পারে)।
2. **টাইপ অ্যালিয়াস (Type Alias) তৈরি করা** – এটি শুধু একটি বিকল্প নাম, মূল টাইপের সাথে পুরোপুরি সমতুল্য।

### ১. নতুন নামযুক্ত টাইপ (Named Type) তৈরি
সিনট্যাক্স:
```go
type TypeName UnderlyingType
```

#### উদাহরণ ১: প্রিমিটিভ টাইপের উপর নতুন টাইপ
```go
package main

import "fmt"

type Age int        // int-এর উপর নতুন টাইপ Age
type Salary float64 // float64-এর উপর নতুন টাইপ Salary

func main() {
    var a Age = 25
    var s Salary = 50000.50

    fmt.Println(a) // 25
    fmt.Println(s) // 50000.5

    // var wrong Age = s  // কম্পাইল এরর! Age এবং Salary আলাদা টাইপ
}
```
**ব্যাখ্যা**: যদিও Age এবং int-এর আন্ডারলাইং টাইপ একই, Go তাদের আলাদা টাইপ হিসেবে বিবেচনা করে। এতে টাইপ সেফটি বাড়ে (যেমন Age-এ Salary অ্যাসাইন করা যাবে না)।

#### উদাহরণ ২: struct দিয়ে নতুন টাইপ
```go
type Person struct {
    Name string
    Age  Age  // উপরে ডিফাইন করা Age টাইপ ব্যবহার
}

func main() {
    p := Person{
        Name: "Rahim",
        Age:  30,
    }
    fmt.Printf("%+v\n", p) // {Name:Rahim Age:30}
}
```

#### উদাহরণ ৩: মেথড যোগ করে টাইপকে আরও শক্তিশালী করা
```go
type Celsius float64

func (c Celsius) String() string {
    return fmt.Sprintf("%.2f°C", c)
}

func main() {
    var temp Celsius = 25.5
    fmt.Println(temp.String()) // 25.50°C
}
```
এখানে Celsius একটি নতুন টাইপ, এবং এর জন্য নিজস্ব মেথড যোগ করা হয়েছে।

### ২. টাইপ অ্যালিয়াস (Type Alias) – Go 1.9 থেকে চালু
সিনট্যাক্স:
```go
type TypeName = UnderlyingType
```
(সমান চিহ্ন `=` ব্যবহার করতে হবে)

#### উদাহরণ:
```go
type ByteSize = float64  // ByteSize এবং float64 পুরোপুরি একই টাইপ

func main() {
    var size ByteSize = 1024.5
    var num float64 = size    // কোনো সমস্যা নেই, একই টাইপ
    fmt.Println(num)
}
```
**পার্থক্য**:
- Named Type (`type Age int`): নতুন টাইপ → মেথড যোগ করা যায়, অন্য টাইপ থেকে আলাদা।
- Type Alias (`type ByteSize = float64`): শুধু বিকল্প নাম → পুরোপুরি সমতুল্য, কোনো নতুনত্ব নেই।

অ্যালিয়াস সাধারণত রিফ্যাক্টরিং বা প্যাকেজ মাইগ্রেশনের সময় ব্যবহার হয়।

### অন্যান্য ব্যবহার
#### অ্যারে, স্লাইস, ম্যাপ, চ্যানেল ইত্যাদির উপর টাইপ তৈরি
```go
type IntSlice []int
type StringMap map[string]string
type Signal chan bool
```

#### ইন্টারফেস টাইপ
```go
type Reader interface {
    Read(p []byte) (n int, err error)
}
```

### সারাংশ টেবিল

| ব্যবহার                  | সিনট্যাক্স                     | ফলাফল                          | উদাহরণ                        |
|--------------------------|--------------------------------|--------------------------------|-------------------------------|
| নতুন নামযুক্ত টাইপ       | `type NewType UnderlyingType` | সম্পূর্ণ নতুন টাইপ (আলাদা আইডেন্টিটি) | `type Age int`               |
| টাইপ অ্যালিয়াস          | `type Alias = UnderlyingType` | পুরোপুরি সমতুল্য টাইপ          | `type ByteSize = float64`    |
| struct টাইপ              | `type Name struct { ... }`     | কম্পোজিট টাইপ                   | `type Person struct {...}`   |
| ইন্টারফেস টাইপ           | `type Name interface { ... }`  | কন্ট্রাক্ট ডিফাইন              | `type Writer interface{...}` |

### কেন "type" কীওয়ার্ড ব্যবহার করবেন?
- **টাইপ সেফটি** বাড়ায় (ভুল টাইপ অ্যাসাইনমেন্ট ধরা পড়ে কম্পাইল টাইমে)।
- কোড আরও **পড়তে সহজ** ও **সেল্ফ-ডকুমেন্টিং** হয়।
- ডোমেইন-স্পেসিফিক টাইপ তৈরি করে বিজনেস লজিক স্পষ্ট করা যায় (যেমন Meter, Second, UserID ইত্যাদি)।

