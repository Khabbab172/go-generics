# Go Generics: Data Structures & Algorithms

This repository provides a **conceptual and practical overview of Go Generics** (introduced in Go 1.18) through the implementation of common **data structures and utility functions**.

The goal of this challenge is to demonstrate how generics enable **reusable, type-safe, and performant code** without sacrificing Go’s simplicity.

---

## 🧠 Core Concepts

### 1. Type Parameters

Type parameters are placeholders for types and are defined using square brackets:

```go
[T any]
```

Common constraints used:

* **`any`**
  Alias for `interface{}`. Used when the function does not require any specific behavior from the type.

* **`comparable`**
  A built-in constraint for types that support `==` and `!=`.
  Required for:

  * map keys
  * set implementations

---

### 2. Zero Values in Generics

In Go, every type has a default zero value:

| Type   | Zero Value |
| ------ | ---------- |
| int    | `0`        |
| string | `""`       |
| bool   | `false`    |

In generic code, you **cannot return `nil`** for a type `T`, because `T` might be a non-pointer type.

Instead, use:

```go
var zero T
return zero
```

This ensures correctness for **all possible types**.

---

## 🏗️ Data Structures Implemented

### Stack (LIFO)

A **Stack** follows the *Last-In, First-Out* principle.

Think of a stack of plates:

* You add plates to the top
* You remove plates from the top

**Operations:**

* `Push` → Adds an element to the stack
* `Pop` → Removes the last element

  * Returns an error if the stack is empty

---

### Queue (FIFO)

A **Queue** follows the *First-In, First-Out* principle.

Like a queue at a bank:

* First person in → First person out

**Operations:**

* `Enqueue` → Adds an element to the back
* `Dequeue` → Removes an element from the front

> ⚠️ Note
> Using slice re-slicing (`q = q[1:]`) can cause memory retention in high-performance systems.
> For this challenge, it is used as the **standard idiomatic approach**.

---

### Set (Unique Elements)

A **Set** stores only unique values.

In Go, this is implemented using:

```go
map[T]struct{}
```

**Why `struct{}`?**

* Empty struct occupies **0 bytes**
* Ideal when only the presence of a key matters
* Most memory-efficient set implementation in Go

---

## 🛠️ Utility Functions (Functional Style)

Generics unlock powerful, reusable slice operations inspired by functional programming.

### Filter

Creates a new slice containing only elements that satisfy a condition.

```go
Filter([]T, func(T) bool) []T
```

---

### Map

Transforms each element of a slice into a new value.

```go
Map([]T, func(T) R) []R
```

Example:

* `[]int → []string`
* `[]int → []int` (squares, doubles, etc.)

---

### Reduce

Folds a slice into a **single value**.

```go
Reduce([]T, initialValue, func(acc, T) acc)
```

Example:

* Sum of numbers
* Product
* String concatenation

---

## 🚀 Usage Examples

Specify the type explicitly using square brackets when initializing:

```go
// Create a stack of integers
myStack := NewStack[int]()

// Create a set of strings
mySet := NewSet[string]()

// Map a list of integers to their squares
nums := []int{1, 2, 3}
squares := Map(nums, func(n int) int {
    return n * n
})
```

---

## 🎯 Why This Project?

* Learn **real-world usage of Go Generics**
* Understand **type constraints and zero values**
* Build reusable **data structures**
* Write **clean, type-safe utility functions**