package utils

import (
	"encoding/json"
	"fmt"
	"time"
)

// Shape interface demonstrates Go interfaces
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle implements Shape
type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Circle implements Shape
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * 3.14159 * c.Radius
}

// DemoInterfaces demonstrates interface usage
func DemoInterfaces() {
	shapes := []Shape{
		Rectangle{Width: 5, Height: 3},
		Circle{Radius: 4},
	}
	
	for _, shape := range shapes {
		fmt.Printf("   Shape: Area=%.2f, Perimeter=%.2f\n", 
			shape.Area(), shape.Perimeter())
	}
}

// DemoErrorHandling demonstrates error handling
func DemoErrorHandling() {
	result, err := divide(10, 2)
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
	} else {
		fmt.Printf("   10 / 2 = %.2f\n", result)
	}
	
	result, err = divide(10, 0)
	if err != nil {
		fmt.Printf("   Error (expected): %v\n", err)
	}
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

// DemoConcurrency demonstrates goroutines and channels
func DemoConcurrency() {
	// Channel for communication
	ch := make(chan string, 3)
	
	// Start goroutines
	go worker("Worker 1", 1*time.Second, ch)
	go worker("Worker 2", 2*time.Second, ch)
	go worker("Worker 3", 1*time.Second, ch)
	
	// Receive results
	for i := 0; i < 3; i++ {
		result := <-ch
		fmt.Printf("   %s\n", result)
	}
}

func worker(name string, duration time.Duration, ch chan<- string) {
	time.Sleep(duration)
	ch <- fmt.Sprintf("%s completed", name)
}

// DemoJSON demonstrates JSON marshaling
func DemoJSON(v interface{}) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
		return
	}
	fmt.Printf("   JSON:\n%s\n", string(data))
}

// DemoPointers demonstrates pointer usage
func DemoPointers() {
	x := 10
	fmt.Printf("   Original value: %d\n", x)
	
	increment(&x)
	fmt.Printf("   After increment: %d\n", x)
	
	ptr := &x
	fmt.Printf("   Pointer value: %d, Address: %p\n", *ptr, ptr)
}

func increment(x *int) {
	*x++
}

// DemoCollections demonstrates slices and maps
func DemoCollections() {
	// Slice
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Printf("   Slice: %v\n", numbers)
	fmt.Printf("   Length: %d, Capacity: %d\n", len(numbers), cap(numbers))
	
	// Map
	ages := map[string]int{
		"Alice": 30,
		"Bob":   25,
		"Charlie": 35,
	}
	fmt.Printf("   Map: %v\n", ages)
	fmt.Printf("   Alice's age: %d\n", ages["Alice"])
	
	// Range over map
	fmt.Printf("   All ages: ")
	for name, age := range ages {
		fmt.Printf("%s:%d ", name, age)
	}
	fmt.Println()
}

