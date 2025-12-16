### গো (Go) প্রোগ্রামিং-এ Interface: পূর্ণাঙ্গ ব্যাখ্যা

গো ভাষায় **interface** হলো সবচেয়ে শক্তিশালী এবং গুরুত্বপূর্ণ ফিচারগুলোর একটি। এটি এক ধরনের **কন্ট্রাক্ট** (চুক্তি) যা বলে দেয় যে কোনো টাইপের মধ্যে কোন কোন মেথড থাকতে হবে। Interface নিজে থেকে কোনো ইমপ্লিমেন্টেশন দেয় না—শুধু মেথডের সিগনেচার (নাম, প্যারামিটার, রিটার্ন টাইপ) ডিক্লেয়ার করে।

গো-তে interface ব্যবহার করে **polymorphism** (একই কোড বিভিন্ন টাইপের সাথে কাজ করা) অর্জন করা হয়। এটি **duck typing**-এর মতো কাজ করে: "যদি কোনো কিছু হাঁসের মতো হাঁটে এবং হাঁসের মতো ডাকে, তাহলে তাকে হাঁস বলা যায়।"

#### Interface কীভাবে ডিক্লেয়ার করবেন?
```go
type নাম interface {
    মেথড১(প্যারামিটার) রিটার্ন_টাইপ
    মেথড২(প্যারামিটার) রিটার্ন_টাইপ
    // আরও মেথড...
}
```

উদাহরণ:
```go
type Speaker interface {
    Speak() string
}
```
এই interface বলছে: যেকোনো টাইপ যদি `Speak() string` নামে একটা মেথড ইমপ্লিমেন্ট করে, সেই টাইপকে Speaker interface হিসেবে ব্যবহার করা যাবে।

#### Interface ইমপ্লিমেন্ট করা (Implicit Implementation)
গো-তে interface ইমপ্লিমেন্ট করতে কোনো `implements` কীওয়ার্ড লাগে না। শুধু প্রয়োজনীয় মেথডগুলো টাইপের সাথে যোগ করলেই স্বয়ংক্রিয়ভাবে interface ইমপ্লিমেন্ট হয়ে যায়।

উদাহরণ:
```go
package main

import "fmt"

type Speaker interface {
    Speak() string
}

// প্রথম টাইপ: Person
type Person struct {
    Name string
}

func (p Person) Speak() string {
    return "হ্যালো, আমি " + p.Name + ", মানুষ।"
}

// দ্বিতীয় টাইপ: Dog
type Dog struct {
    Name string
}

func (d Dog) Speak() string {
    return "ভাউ ভাউ! আমার নাম " + d.Name
}

func greet(s Speaker) {
    fmt.Println(s.Speak())
}

func main() {
    p := Person{Name: "রহিম"}
    d := Dog{Name: "টমি"}

    greet(p)  // হ্যালো, আমি রহিম, মানুষ।
    greet(d)  // ভাউ ভাউ! আমার নাম টমি
}
```
এখানে `Person` এবং `Dog` দুটোই `Speaker` interface ইমপ্লিমেন্ট করেছে শুধু `Speak()` মেথড যোগ করার কারণে। `greet` ফাংশন যেকোনো Speaker টাইপ নিতে পারে।

#### Empty Interface (interface{})
```go
var anything interface{}
```
- এটাকে বলা হয় **empty interface**।
- এর কোনো মেথড নেই, তাই **সব টাইপ** এটি ইমপ্লিমেন্ট করে।
- এটি অন্য ভাষায় `any` বা `Object` টাইপের মতো।
- ব্যবহার: যখন কোনো ফাংশন যেকোনো ধরনের ডাটা নিতে চায়।
```go
func printAnything(x interface{}) {
    fmt.Println(x)
}
```

#### Type Assertion এবং Type Switch
interface{} থেকে আসল টাইপ বের করতে type assertion ব্যবহার করা হয়।
```go
var i interface{} = "হ্যালো"

s := i.(string)  // type assertion
fmt.Println(s)   // হ্যালো

// নিরাপদ assertion (দ্বিতীয় ভ্যালু ok বলে দেয় সফল কি না)
s2, ok := i.(string)
if ok {
    fmt.Println(s2)
}

// ভুল টাইপ হলে panic হয় (unsafe assertion)
n := i.(int)  // panic!
```

Type switch:
```go
func describe(i interface{}) {
    switch v := i.(type) {
    case string:
        fmt.Printf("স্ট্রিং: %s\n", v)
    case int:
        fmt.Printf("ইন্টিজার: %d\n", v)
    default:
        fmt.Printf("অজানা টাইপ: %T\n", v)
    }
}
```

#### বাস্তব উদাহরণ: Shape interface
```go
type Shape interface {
    Area() float64
    Perimeter() float64
}

type Rectangle struct {
    Width, Height float64
}

func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return 3.1416 * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
    return 2 * 3.1416 * c.Radius
}

func printShapeInfo(s Shape) {
    fmt.Printf("ক্ষেত্রফল: %.2f, পরিধি: %.2f\n", s.Area(), s.Perimeter())
}

func main() {
    r := Rectangle{Width: 5, Height: 3}
    c := Circle{Radius: 4}

    printShapeInfo(r)  // ক্ষেত্রফল: 15.00, পরিধি: 16.00
    printShapeInfo(c)  // ক্ষেত্রফল: 50.27, পরিধি: 25.13
}
```

#### Interface-এর সুবিধা
- কোডকে flexible এবং reusable করে।
- টেস্টিং সহজ হয় (mock interface বানিয়ে টেস্ট করা যায়)।
- Dependency injection সহজ।
- বড় প্রোজেক্টে abstraction তৈরি করতে সাহায্য করে।

#### গুরুত্বপূর্ণ কথা
- Interface ছোট রাখুন (১-৩টা মেথড) — এটাই গো-এর স্টাইল।
- বড় interface-কে ছোট ছোট interface-এ ভাগ করুন।
- `error` interface গো-এর বিল্ট-ইন: `type error interface { Error() string }`

Interface বোঝা গো প্রোগ্রামিং-এর একটা মাইলফলক। এটি শিখে নিলে আপনি গো-এর আসল শক্তি বুঝতে পারবেন। প্র্যাকটিস করুন বিভিন্ন interface তৈরি করে এবং বিভিন্ন struct দিয়ে ইমপ্লিমেন্ট করে। 

### গো (Go) প্রোগ্রামিং-এ Interface Embedding: পূর্ণাঙ্গ ব্যাখ্যা

গো ভাষায় **Interface Embedding** হলো একটি interface-এর ভিতরে অন্য এক বা একাধিক interface কে অন্তর্ভুক্ত (embed) করার প্রক্রিয়া। এর মাধ্যমে আপনি ছোট ছোট interface থেকে বড় এবং আরও জটিল interface তৈরি করতে পারেন। এটি গো-এর "composition over inheritance" নীতির একটি উদাহরণ।

#### কেন Interface Embedding ব্যবহার করবেন?
- কোড রিপিটিশন কমায়।
- ছোট এবং সিঙ্গল-রেসপনসিবিলিটি interface তৈরি করে পরে সেগুলোকে কম্বাইন করা যায়।
- বড় interface কে সহজে ম্যানেজ করা যায়।
- গো-এর স্ট্যান্ডার্ড লাইব্রেরিতে এটি অনেক ব্যবহার হয় (যেমন `io.ReadWriter`)।

#### সিনট্যাক্স
একটি interface-এ অন্য interface কে embed করতে শুধু interface-এর নাম লিখতে হয় (কোনো কীওয়ার্ড লাগে না)।

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

// Embedding: Reader এবং Writer কে একসাথে embed করা হয়েছে
type ReadWriter interface {
    Reader   // embed করা
    Writer   // embed করা
}
```

এখন `ReadWriter` interface-এ `Read()` এবং `Write()` দুটো মেথডই আছে।

#### আরও উদাহরণ
```go
package main

import "fmt"

// ছোট interface গুলো
type Speaker interface {
    Speak() string
}

type Walker interface {
    Walk() string
}

type Eater interface {
    Eat() string
}

// বড় interface: একাধিক embed
type Human interface {
    Speaker   // Speak() মেথড
    Walker    // Walk() মেথড
    Eater     // Eat() মেথড
    // অতিরিক্ত মেথড যোগ করা যায়
    Sleep() string
}

// একটি struct যা Human interface ইমপ্লিমেন্ট করে
type Person struct {
    Name string
}

func (p Person) Speak() string {
    return p.Name + " বলছে: হ্যালো!"
}

func (p Person) Walk() string {
    return p.Name + " হাঁটছে।"
}

func (p Person) Eat() string {
    return p.Name + " খাচ্ছে।"
}

func (p Person) Sleep() string {
    return p.Name + " ঘুমাচ্ছে।"
}

// ফাংশন যা Human interface নেয়
func describe(h Human) {
    fmt.Println(h.Speak())
    fmt.Println(h.Walk())
    fmt.Println(h.Eat())
    fmt.Println(h.Sleep())
}

func main() {
    p := Person{Name: "রহিম"}
    describe(p)
}
```

**আউটপুট:**
```
রহিম বলছে: হ্যালো!
রহিম হাঁটছে।
রহিম খাচ্ছে।
রহিম ঘুমাচ্ছে।
```

এখানে `Person` struct শুধু প্রয়োজনীয় মেথডগুলো ইমপ্লিমেন্ট করেছে, কিন্তু `Human` interface-এর সব মেথড (embedded সহ) পেয়েছে।

#### একাধিক Embedding এবং নাম কনফ্লিক্ট
যদি দুটো embedded interface-এ একই নামের মেথড থাকে, তাহলে কনফ্লিক্ট হয়। সেক্ষেত্রে বড় interface-এ সেই মেথডটি অ্যাম্বিগুয়াস হয়ে যায় এবং ইমপ্লিমেন্ট করা টাইপকে অবশ্যই সেই মেথড ওভাররাইড করতে হয়।

#### গো স্ট্যান্ডার্ড লাইব্রেরির উদাহরণ
গো-এর `io` প্যাকেজে embedding এর সুন্দর ব্যবহার আছে:

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

type Closer interface {
    Close() error
}

// Embedding দিয়ে তৈরি
type ReadWriter interface {
    Reader
    Writer
}

type ReadCloser interface {
    Reader
    Closer
}

type WriteCloser interface {
    Writer
    Closer
}

type ReadWriteCloser interface {
    Reader
    Writer
    Closer
    // অথবা ReadWriter এবং Closer embed করা যায়
    // ReadWriter
    // Closer
}
```

এভাবে ছোট interface থেকে প্রয়োজন অনুযায়ী বড় interface তৈরি করা হয়।

#### গুরুত্বপূর্ণ নিয়ম
- Embedded interface-এর মেথডগুলো স্বয়ংক্রিয়ভাবে নতুন interface-এ চলে আসে।
- আপনি নতুন মেথডও যোগ করতে পারেন।
- Embedding শুধু interface-এই সম্ভব (struct-এও embedding আছে, কিন্তু সেটা anonymous field দিয়ে)।
- Embedding চেইন করা যায়: A embed B, B embed C → A তে C-এর মেথডও আসবে।

Interface Embedding গো-এর একটি খুবই শক্তিশালী ফিচার যা কোডকে পরিষ্কার, মডুলার এবং রক্ষণাবেক্ষণযোগ্য করে। এটি ব্যবহার করে আপনি সুন্দর abstraction তৈরি করতে পারবেন। প্র্যাকটিস করুন নিজে কয়েকটা ছোট interface তৈরি করে সেগুলোকে embed করে বড় interface বানিয়ে। 