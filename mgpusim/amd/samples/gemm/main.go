package main

import (
	"flag"

	"github.com/sarchlab/mgpusim/v4/amd/benchmarks/dnn/gemm"
	"github.com/sarchlab/mgpusim/v4/amd/samples/runner"
)

var iFlag = flag.Int("num_i", 32, "Dunno")
var jFlag = flag.Int("num_j", 32, "Dunno")
var kFlag = flag.Int("num_k", 32, "Dunno")

func main() {
	flag.Parse()

	runner := new(runner.Runner).ParseFlag().Init()

	benchmark := gemm.NewBenchmark(runner.Driver())
	benchmark.NI = *iFlag
	benchmark.NJ = *jFlag
	benchmark.NK = *kFlag
	benchmark.Alpha = 42123.0
	benchmark.Beta = 324.0

	runner.AddBenchmark(benchmark)

	runner.Run()
}
