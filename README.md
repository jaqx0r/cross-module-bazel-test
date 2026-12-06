# cross module bazel test

This repo demonstrates a pair of bazel modules that have a dependency on each
other, but the build graph in each is acyclic.

Both the `a` and `b` modules contain a go binary and a protobuf, and both
modules' go binaries depend on each other's protobufs.

This is intended to simulate two repos with client and server binaries that
communicate with each other; imagine a larger organisation with a plan to
migrate several repos to a single monorepo, this demonstrates an intermediate
step: it is possible to bazelify the exising repos before attempting a
repository merge, so that the build systems are mergeable first. (An alternate
path is to merge the repos first, leaving their build systems in place, first,
which in my opinion is more developer friction and riskier to the produced
artifacts.)


The repo graph and build graph for `b`:

`bazel mod graph`:
``` text 
<root> (b@_)
├───a@_ 
│   ├───<root> (b@_)(cycle) 

```

`bazel query --notool_deps --noimplicit_deps "deps(//:b)" --output graph`

``` text
digraph mygraph {
  node [shape=box];
  "//:b"
  "//:b" -> "//:b_lib"
  "//:b_lib"
  "//:b_lib" -> "//:b.go"
  "//:b_lib" -> "@a//proto:proto"
  "//:b_lib" -> "//proto:proto"
  "//proto:proto"
  "//proto:proto" -> "//proto:b_go_proto"
  "//proto:b_go_proto"
  "//proto:b_go_proto" -> "//proto:b_proto"
  "//proto:b_proto"
  "//proto:b_proto" -> "//proto:b.proto"
  "//proto:b.proto"
  "@a//proto:proto"
  "@a//proto:proto" -> "@a//proto:a_go_proto"
  "@a//proto:a_go_proto"
  "@a//proto:a_go_proto" -> "@a//proto:a_proto"
  "@a//proto:a_proto"
  "@a//proto:a_proto" -> "@a//proto:a.proto"
  "@a//proto:a.proto"
  "//:b.go"
}

```

and likewise for `a`.
