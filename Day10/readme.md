# Movie CRUD API Documentation (Go Standard Library)

এটি একটি সিম্পল RESTful API যা মুভির তথ্য ম্যানেজ করার জন্য তৈরি করা হয়েছে। API টি সম্পূর্ণ Go-এর স্ট্যান্ডার্ড `net/http` প্যাকেজ দিয়ে লেখা — কোনো থার্ড-পার্টি রাউটার বা ফ্রেমওয়ার্ক (যেমন Gorilla Mux, Gin, Echo) ব্যবহার করা হয়নি।

**Base URL**: `http://localhost:8000`

**Content-Type**: সব রেসপন্স এবং রিকোয়েস্ট JSON ফরম্যাটে হবে।

## Data Models

### Movie
```json
{
  "id": "string",           // Unique identifier (string)
  "isbn": integer,          // ISBN number
  "title": "string",        // Movie title
  "director": {
    "firstName": "string",
    "lastName": "string"
  }
}
```

### Director
```json
{
  "firstName": "string",
  "lastName": "string"
}
```

## Endpoints

### 1. Get All Movies
- **Method**: `GET`
- **Path**: `/movies`
- **Description**: সব মুভির লিস্ট রিটার্ন করে।
- **Response**:
  - **200 OK** → Array of Movie objects
- **Example Response**:
  ```json
  [
    {
      "id": "1",
      "isbn": 438227,
      "title": "Movie 1",
      "director": {
        "firstName": "John",
        "lastName": "Doe"
      }
    },
    {
      "id": "2",
      "isbn": 45445,
      "title": "Movie 2",
      "director": {
        "firstName": "Steve",
        "lastName": "Smith"
      }
    }
  ]
  ```

### 2. Get Movie by ID
- **Method**: `GET`
- **Path**: `/movies/{id}`
- **Description**: নির্দিষ্ট ID-এর মুভির তথ্য রিটার্ন করে।
- **Path Parameter**:
  - `id` (string) → Movie ID
- **Response**:
  - **200 OK** → Movie object
  - **404 Not Found** → যদি মুভি না পাওয়া যায়
- **Example**: `GET /movies/1`

### 3. Create New Movie
- **Method**: `POST`
- **Path**: `/movies`
- **Description**: নতুন মুভি তৈরি করে। ID স্বয়ংক্রিয়ভাবে জেনারেট হয়।
- **Request Body**: Movie object (ID ছাড়া)
- **Response**:
  - **201 Created** → Created movie object (with new ID)
  - **400 Bad Request** → Invalid JSON
- **Example Request Body**:
  ```json
  {
    "isbn": 123456,
    "title": "New Movie",
    "director": {
      "firstName": "Christopher",
      "lastName": "Nolan"
    }
  }
  ```

### 4. Update Movie by ID
- **Method**: `PUT`
- **Path**: `/movies/{id}`
- **Description**: নির্দিষ্ট ID-এর মুভি সম্পূর্ণ আপডেট (replace) করে। ID পরিবর্তন হয় না।
- **Path Parameter**:
  - `id` (string) → Movie ID
- **Request Body**: Updated Movie object (ID ছাড়া দিলেও চলবে)
- **Response**:
  - **200 OK** → Updated movie object
  - **404 Not Found** → যদি মুভি না পাওয়া যায়
  - **400 Bad Request** → Invalid JSON

### 5. Delete Movie by ID
- **Method**: `DELETE`
- **Path**: `/movies/{id}`
- **Description**: নির্দিষ্ট ID-এর মুভি ডিলিট করে।
- **Path Parameter**:
  - `id` (string) → Movie ID
- **Response**:
  - **204 No Content** → সফলভাবে ডিলিট হলে (কোনো বডি নেই)
  - **404 Not Found** → যদি মুভি না পাওয়া যায়

## Error Responses
সব এররে JSON ফরম্যাটে মেসেজ রিটার্ন হয় না (স্ট্যান্ডার্ড http.Error ব্যবহার করা হয়েছে), শুধু টেক্সট মেসেজ এবং স্ট্যাটাস কোড।

- **400 Bad Request** → Invalid input or JSON
- **404 Not Found** → Resource not found
- **405 Method Not Allowed** → Wrong HTTP method (স্বয়ংক্রিয়ভাবে Go দেয়)
- **500 Internal Server Error** → Unexpected server error (এখানে নেই)

## How to Run
1. Go 1.22 বা তার উপরের ভার্সন ইন্সটল করুন।
2. ফাইলটি `main.go` নামে সেভ করুন।
3. টার্মিনালে রান করুন:
   ```bash
   go run main.go
   ```
4. সার্ভার চলবে: `http://localhost:8000`

## Features
- In-memory storage (রানটাইমে ডাটা সেভ থাকে, রিস্টার্ট করলে হারিয়ে যায়)
- No external dependencies
- Clean routing using Go 1.22+ method-based `HandleFunc`
- Automatic trailing slash handling (`/movies` এবং `/movies/` দুটোই কাজ করে)

এই API টি লার্নিং, প্রোটোটাইপিং বা ছোট প্রজেক্টের জন্য আদর্শ। প্রোডাকশনে ব্যবহার করতে চাইলে ডাটাবেস (PostgreSQL/MySQL), ভ্যালিডেশন, অথেনটিকেশন যোগ করতে হবে।

