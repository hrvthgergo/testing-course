/*
test file rules:
- test files must live in the same directory as the code they are testing
- test files must end with the suffix "_test.go"

within a *_test.go file:
tests in go are all functions, and
- the function name must start with the word "Test"
- the function must take one argument of type *testing.T
- the function must return nothing

to run tests:
- go test -v .
- go test -cover .
- go test -coverprofile=coverage.out .
- go tool cover -html=coverage.out

table tests:
- primeTests is a table of tests
- insted of repeating the same code, we can define out test cases within a struct,
that designed to hanlde test scenarios according to the functionality we want to test
*/

package main

import "testing"

// start with Test with capital T and what comes after that ca be anything except a lowercase letter
func Test_isPrime(t *testing.T) {
	primeTests := []struct {
		name     string
		testNum  int
		expected bool
		msg      string
	}{
		{"prime", 7, true, "7 is a prime number"},
		{"not prime", 10, false, "10 is not a prime number, it is divisible by 2"},
		{"not prime by def", 0, false, "0 is not a prime number, by definition"},
		{"not prime negative", -1, false, "-1 negative numbers are not prime numbers, by definition"},
	}

	for _, e := range primeTests {
		result, msg := isPrime(e.testNum)
		if e.expected && !result {
			t.Errorf("%s expected true, but got false", e.name)
		}
		if !e.expected && result {
			t.Errorf("%s expected false, but got true", e.name)
		}

		if e.msg != msg {
			t.Errorf("%s expected %s, but got %s", e.name, e.msg, msg)
		}
	}
}
