package main

import "testing"

func TestGreetUser_FlagOff(t *testing.T) {
	got := GreetUser("Alice")
	want := "Hello, World!"
	if got != want {
		t.Errorf("GreetUser() = %q; want %q", got, want)
	}
}
