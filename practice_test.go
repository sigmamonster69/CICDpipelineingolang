package cicdpipelineingolang

import "testing"

func TestGreeting(t *testing.T) {
	if got := Greeting("Sam"); got != "Hello, Sam!" {
		t.Errorf("Greeting(%q) = %q, want %q", "Sam", got, "Hello, Sam!")
	}
}

func TestAddPractice(t *testing.T) {
	tests := []struct{ a, b, want int }{
		{2, 3, 5},
		{-1, 1, 0},
		{0, 0, 0},
	}
	for _, tt := range tests {
		if got := Add(tt.a, tt.b); got != tt.want {
			t.Errorf("Add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestFactorial(t *testing.T) {
	tests := []struct{ n, want int }{
		{0, 1},
		{1, 1},
		{5, 120},
		{10, 3628800},
		{-3, 0},
	}
	for _, tt := range tests {
		if got := Factorial(tt.n); got != tt.want {
			t.Errorf("Factorial(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}

func TestFibonacci(t *testing.T) {
	tests := []struct{ n, want int }{
		{0, 0},
		{1, 1},
		{2, 1},
		{10, 55},
		{-1, 0},
	}
	for _, tt := range tests {
		if got := Fibonacci(tt.n); got != tt.want {
			t.Errorf("Fibonacci(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}

func TestReverseString(t *testing.T) {
	if got := ReverseString("hello"); got != "olleh" {
		t.Errorf("ReverseString(%q) = %q, want %q", "hello", got, "olleh")
	}
	if got := ReverseString(""); got != "" {
		t.Errorf("ReverseString(%q) = %q, want %q", "", got, "")
	}
}

func TestIsPalindrome(t *testing.T) {
	if !IsPalindrome("racecar") {
		t.Error("IsPalindrome(\"racecar\") = false, want true")
	}
	if IsPalindrome("hello") {
		t.Error("IsPalindrome(\"hello\") = true, want false")
	}
}

func TestMaxMinAbs(t *testing.T) {
	if got := Max(3, 7); got != 7 {
		t.Errorf("Max(3, 7) = %d, want 7", got)
	}
	if got := Min(3, 7); got != 3 {
		t.Errorf("Min(3, 7) = %d, want 3", got)
	}
	if got := Abs(-5); got != 5 {
		t.Errorf("Abs(-5) = %d, want 5", got)
	}
}

func TestIsOdd(t *testing.T) {
	if !IsOdd(3) {
		t.Error("IsOdd(3) = false, want true")
	}
	if IsOdd(4) {
		t.Error("IsOdd(4) = true, want false")
	}
}
