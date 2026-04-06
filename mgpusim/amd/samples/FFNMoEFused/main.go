package main

import (
	"flag"

	_ "net/http/pprof"

	ffnmoe "github.com/sarchlab/mgpusim/v4/amd/benchmarks/mccl/FFNMoEFused"
	"github.com/sarchlab/mgpusim/v4/amd/samples/runner"
)

var M = flag.Int("M", 64, "M")
var N1 = flag.Int("N1", 64, "N")
var N2 = flag.Int("N2", 128, "N")
var K = flag.Int("K", 64, "K common aixs")
var ChunkSize = flag.Int("chunksize", 4096, "The size of buf size in collective.")

func main() {
	flag.Parse()

	runner := new(runner.Runner).ParseFlag().Init()

	benchmark := ffnmoe.NewBenchmark(runner.Driver())
	benchmark.M = uint32(*M)
	benchmark.N1 = uint32(*N1)
	benchmark.N2 = uint32(*N2)
	benchmark.K1 = uint32(*K)
	benchmark.ChunkSize = uint32(*ChunkSize)

	runner.AddBenchmark(benchmark)

	runner.Run()
}
