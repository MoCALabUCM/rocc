package main

import (
	"flag"

	tiledgemm "github.com/sarchlab/mgpusim/v4/amd/benchmarks/dnn/tiled_gemm"
	"github.com/sarchlab/mgpusim/v4/amd/samples/runner"
)

var iFlag = flag.Int("num_i", 64, "Dunno")
var jFlag = flag.Int("num_j", 64, "Dunno")
var kFlag = flag.Int("num_k", 64, "Dunno")

func main() {
	flag.Parse()

	runner := new(runner.Runner).ParseFlag().Init()

	benchmark := tiledgemm.NewBenchmark(runner.Driver())
	benchmark.NI = *iFlag
	benchmark.NJ = *jFlag
	benchmark.NK = *kFlag
	benchmark.Alpha = 1
	benchmark.Beta = 1

	runner.AddBenchmark(benchmark)

	runner.Run()
}
