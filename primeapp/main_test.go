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
*/

package main

import "testing"

// start with Test with capital T and what comes after that ca be anything except a lowercase letter
func Test_isPrime(t *testing.T) {
	result, msg := isPrime(0)
	if result {
		t.Errorf("with %d as test parameter, got true, but expected fales", 0)
	}

	if msg != "0 is not prime, by definition" {
		t.Error("wrong message returned:", msg)
	}

}
