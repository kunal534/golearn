package fizzbuzz

import "fmt"

// FizzBuzz prints numbers from 1 to 100, replacing multiples of 3 with
// "Fizz", multiples of 5 with "Buzz", and multiples of both with "FizzBuzz".
func FizzBuzz() {
    for i := 1; i <= 100; i++ {
        if i%15 == 0 {
            fmt.Println("FizzBuzz")
        } else if i%3 == 0 {
            fmt.Println("Fizz")
        } else if i%5 == 0 {
            fmt.Println("Buzz")
        } else {
            fmt.Println(i)
        }
    }
}
