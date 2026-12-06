# cross module bazel test

This repo demonstrates a pair of bazel modules that have a dependency on each
other, but the build graph in each is acyclic.

Both the `a` and `b` modules contain a go binary and a protobuf, and both
modules go binaries depend on each other's protobufs.

This is intended to simulate two repos with client and server binaries that
communicate with each other; imagine a larger organisation with a plan to
migrate several repos to a single monorepo, this demonstrates an intermediate
step: it is possible to bazelify the exising repos before attempting a
repository merge, so that the build systems are mergeable first. (An alternate
path is to merge the repos first, leaving their build systems in place, first,
which in my opinion is more developer friction and riskier to the produced
artifacts.)
