package fizzbuzz

import (
    "bytes"
    "fmt"
    "strings"
    "testing"
)

func captureOutput(f func()) string {
    var buf bytes.Buffer
    origPrintln := fmt.Println
    fmt.Println = func(a ...interface{}) (n int, err error) {
        return fmt.Fprintln(&buf, a...)
    }
    defer func() { fmt.Println = origPrintln }()
    f()
    return buf.String()
}

func TestFizzBuzz(t *testing.T) {
    output := captureOutput(FizzBuzz)
    expectedStrings := []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"}
    for _, e := range expectedStrings {
        if !strings.Contains(output, e) {
            t.Errorf("Expected '%s' in output", e)
        }
    }
}
