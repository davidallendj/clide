package project

import (
	"reflect"
	"testing"
)

func TestSplitPkgConfigFlags(t *testing.T) {
	got, err := splitFlags(`-I/some\ path -DNAME="hello world" '-L/path with spaces' -lm -DVALUE='$HOME'`)
	want := []string{"-I/some path", "-DNAME=hello world", "-L/path with spaces", "-lm", "-DVALUE=$HOME"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("splitFlags = %q, %v; want %q", got, err, want)
	}
	if _, err := splitFlags(`"-Ibroken`); err == nil {
		t.Fatal("accepted unterminated quote")
	}
}
