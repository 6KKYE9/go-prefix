package main

import "testing"

func TestApplyPrefix(t *testing.T) {
	got := applyPrefix([]string{"a", "b"}, "x", "y")
	want := []string{"xay", "xby"}
	if len(got) != len(want) {
		t.Fatalf("长度不符: %#v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("结果不符: %#v", got)
		}
	}
}

func TestApplyPrefixEmpty(t *testing.T) {
	got := applyPrefix([]string{"a"}, "", "")
	if got[0] != "a" {
		t.Fatalf("空前后缀应原样: %#v", got)
	}
}
