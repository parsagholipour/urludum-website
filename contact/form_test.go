package main

import "testing"

func TestParseAnswer(t *testing.T) {
	for in, want := range map[string]int{"11": 11, " 7 ": 7, "Eleven": 11, "three": 3} {
		if got, ok := parseAnswer(in); !ok || got != want {
			t.Errorf("parseAnswer(%q) = %d, %v", in, got, ok)
		}
	}
	if _, ok := parseAnswer("lots"); ok {
		t.Errorf("parseAnswer(lots) ok")
	}
}

func TestValidEmail(t *testing.T) {
	for in, want := range map[string]bool{
		"a@example.com": true, "first.last+tag@sub.example.co": true,
		"no-at.example.com": false, "a@localhost": false, "Ada <a@example.com>": false, "a@example.com\nBcc: x@y.z": false, "": false,
	} {
		if got := validEmail(singleLine(in)); got != want {
			t.Errorf("validEmail(%q) = %v", in, got)
		}
	}
}
