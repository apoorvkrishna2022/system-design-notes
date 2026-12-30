package main

import "testing"

func TestFamiliesWorkEndToEnd(t *testing.T) {
	for _, f := range []CloudFactory{NewAlphaCloud(), NewBetaCloud()} {
		Upload(f, "a", []byte("abc"))
		if n, err := Process(f); err != nil || n != 3 {
			t.Fatalf("n=%d err=%v", n, err)
		}
	}
}

func TestMixedFamilyFails(t *testing.T) {
	a := NewAlphaCloud()
	Upload(a, "a", []byte("abc"))
	if _, err := Process(mixed{a, NewBetaCloud().BlobStore()}); err == nil {
		t.Fatal("expected mismatch error")
	}
}
