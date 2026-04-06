package main

import (
	"flag"

	"github.com/sarchlab/mgpusim/v4/amd/benchmarks/dnn/mlp"
	"github.com/sarchlab/mgpusim/v4/amd/samples/runner"
)

var MFlag = flag.Int("M", 32, "Dunno")
var K1Flag = flag.Int("K1", 32, "Dunno")
var N1Flag = flag.Int("N1", 32, "Dunno")
var N2Flag = flag.Int("N2", 32, "Dunno")

func main() {
	flag.Parse()

	runner := new(runner.Runner).ParseFlag().Init()

	benchmark := mlp.NewBenchmark(runner.Driver())
	benchmark.M = *MFlag
	benchmark.K1 = *K1Flag
	benchmark.N1 = *N1Flag
	benchmark.N2 = *N2Flag
	benchmark.Alpha1 = 1
	benchmark.Beta1 = 0
	benchmark.Alpha2 = 1
	benchmark.Beta2 = 0

	runner.AddBenchmark(benchmark)

	runner.Run()
}
