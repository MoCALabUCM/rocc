package main

import (
	"flag"

	_ "net/http/pprof"

	fusedffnbackward "github.com/sarchlab/mgpusim/v4/amd/benchmarks/mccl/FusedFFNBackward"
	"github.com/sarchlab/mgpusim/v4/amd/samples/runner"
)

var M = flag.Int("M", 1024, "M")
var N1 = flag.Int("N1", 1024, "N")
var N2 = flag.Int("N2", 1024, "N")
var K = flag.Int("K", 1024, "K common aixs")
var ChunkSize = flag.Int("chunksize", 8192, "The size of buf size in collective.")

func main() {
	flag.Parse()

	runner := new(runner.Runner).ParseFlag().Init()

	benchmark := fusedffnbackward.NewBenchmark(runner.Driver())
	benchmark.M = uint32(*M)
	benchmark.N1 = uint32(*N1)
	benchmark.N2 = uint32(*N2)
	benchmark.K1 = uint32(*K)
	benchmark.ChunkSize = uint32(*ChunkSize)

	runner.AddBenchmark(benchmark)

	runner.Run()
}
