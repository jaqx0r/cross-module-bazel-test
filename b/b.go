package main

import (
	"fmt"
	apb "github.com/jaqx0r/cross-module-bazel-test/a/proto"
	bpb "github.com/jaqx0r/cross-module-bazel-test/b/proto"
)

func main() {
	a := &apb.A{}
	b := &bpb.B{}
	fmt.Printf("%v\n%v\n", a, b)
}
