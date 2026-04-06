package rowlinaer

import (
	"fmt"
	"math/rand"

	"github.com/sarchlab/mgpusim/v4/amd/benchmarks/amdappsdk/matrixmultiplication"
	tiledgemm "github.com/sarchlab/mgpusim/v4/amd/benchmarks/dnn/tiled_gemm"
	"github.com/sarchlab/mgpusim/v4/amd/benchmarks/mccl"
	"github.com/sarchlab/mgpusim/v4/amd/driver"
)

func initMem(NI, NJ, NK uint32) (*matrixmultiplication.Matrix, *matrixmultiplication.Matrix) {
	rand.Seed(0)

	MatrixA := matrixmultiplication.NewMatrix(NI, NK)
	for i := uint32(0); i < NI; i++ {
		for j := uint32(0); j < NK; j++ {
			MatrixA.Data[j*NI+i] = 1
			//b.MatrixA.Data[j*b.X+i] = float32(j*b.X + i)
		}
	}

	MatrixB := matrixmultiplication.NewMatrix(NK, NJ)
	for i := uint32(0); i < NK; i++ {
		for j := uint32(0); j < NJ; j++ {
			MatrixB.Data[j*NK+i] = 2
			//b.MatrixB.Data[j*b.Z+i] = float32(j*b.Z + i)
		}
	}
	return MatrixA, MatrixB
}

type Benchmark struct {
	driver  *driver.Driver
	context *driver.Context
	gpus    []int
	queues  []*driver.CommandQueue
	M, N, K uint32

	h_MatrixA, h_MatrixB *matrixmultiplication.Matrix
	h_MatrixC            []float32
	d_MatrixC            []driver.Ptr

	mm        *tiledgemm.Benchmark
	ChunkSize uint32

	comms []*mccl.Communicator
	res   []driver.Ptr
}

func NewBenchmark(driver *driver.Driver) *Benchmark {
	b := new(Benchmark)
	b.driver = driver
	b.context = driver.Init()
	b.driver.Run()
	b.mm = tiledgemm.NewBenchmarkWithExistingContext(b.driver, b.context, "gemm")
	b.ChunkSize = 8192 // need some reference here
	return b
}

func (b *Benchmark) SelectGPU(gpus []int) {
	b.gpus = gpus
}

func (b *Benchmark) Run() {
	b.initMem()
	b.exec()
}

// SetUnifiedMemory uses Unified Memory
func (b *Benchmark) SetUnifiedMemory() {
	panic("not implemented")
}

func (b *Benchmark) initMem() {
	b.h_MatrixA, b.h_MatrixB = initMem(b.M, b.N, b.K)

	b.queues = make([]*driver.CommandQueue, len(b.gpus))
	b.d_MatrixC = make([]driver.Ptr, len(b.gpus)+1)

	b.mm.SelectGPU(b.gpus)
}

func (b *Benchmark) exec() {

	for _, gpuID := range b.gpus {
		_, _, d_MatrixC := b.mm.ExecWithOutCopyBackInOneGpu(b.h_MatrixA, b.h_MatrixB, gpuID, b.queues)
		b.d_MatrixC[gpuID] = d_MatrixC
	}

	for _, q := range b.queues {
		b.driver.DrainCommandQueue(q)
	}

	dataSize := uint32(b.N * b.M)
	for i := 0; i < len(b.gpus); i++ {
		tmp := make([]float32, uint64(dataSize))
		b.driver.SelectGPU(b.context, i+1)
		b.driver.MemCopyD2H(b.context, tmp, b.d_MatrixC[i+1])
		// for j := 0; j < int(dataSize); j++ {
		// 	fmt.Printf("%f, ", tmp[j])
		// }
		// fmt.Printf("\n")
		// fmt.Printf("\n")
	}

	datas := make([]driver.Ptr, len(b.gpus))
	bufs := make([]driver.Ptr, len(b.gpus))
	// let's assume the data size 1/8 of the total size
	// b.ChunkSize = 8192
	b.ChunkSize = 128 * 1024 // 512 KB
	for i := 0; i < len(b.gpus); i++ {
		b.driver.SelectGPU(b.context, i+1)

		data := b.d_MatrixC[i+1]
		datas[i] = data

		buf := b.driver.AllocateMemory(b.context, uint64(b.ChunkSize*4))
		bufs[i] = buf
	}

	fmt.Println("GEMM Finished at", b.driver.CurrentTime())
	b.comms = mccl.CommInitAll((len(b.gpus)), b.driver, b.context, b.gpus)
	mccl.AllReduceRing(b.driver, b.comms, datas, int(dataSize), bufs, int(b.ChunkSize))
	b.res = datas
}

func (b *Benchmark) Verify() {
	gpuNum := len(b.gpus)
	dataSize := uint32(b.N * b.M)
	for i := 0; i < gpuNum; i++ {
		tmp := make([]float32, uint64(dataSize))
		b.driver.SelectGPU(b.context, i+1)
		b.driver.MemCopyD2H(b.context, tmp, b.res[i])
		for j := 0; j < int(dataSize); j++ {
			fmt.Printf("%f, ", tmp[j])
		}
		fmt.Printf("\n")
		fmt.Printf("\n")
	}
}
