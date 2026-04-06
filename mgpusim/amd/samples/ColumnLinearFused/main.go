package main

import (
	"flag"

	_ "net/http/pprof"

	columnlinear "github.com/sarchlab/mgpusim/v4/amd/benchmarks/mccl/ColumnLinearFused"
	"github.com/sarchlab/mgpusim/v4/amd/samples/runner"
)

var M = flag.Int("M", 64, "M")
var N = flag.Int("N", 64, "N")
var K = flag.Int("K", 64, "K common aixs")
var ChunkSize = flag.Int("chunksize", 4096, "The size of buf size in collective.")

func main() {
	flag.Parse()

	runner := new(runner.Runner).ParseFlag().Init()

	benchmark := columnlinear.NewBenchmark(runner.Driver())
	benchmark.M = uint32(*M)
	benchmark.N = uint32(*N)
	benchmark.K = uint32(*K)
	benchmark.ChunkSize = uint32(*ChunkSize)

	runner.AddBenchmark(benchmark)

	runner.Run()
}
