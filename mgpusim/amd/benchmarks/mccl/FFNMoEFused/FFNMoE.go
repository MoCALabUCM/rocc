package ffnmoe

import (
	"math/rand"

	"github.com/sarchlab/mgpusim/v4/amd/benchmarks/amdappsdk/matrixmultiplication"
	"github.com/sarchlab/mgpusim/v4/amd/benchmarks/dnn/mlp"
	"github.com/sarchlab/mgpusim/v4/amd/benchmarks/mccl"
	"github.com/sarchlab/mgpusim/v4/amd/driver"
)

func initMem(M, K1, N1, N2 uint32) (*matrixmultiplication.Matrix, *matrixmultiplication.Matrix, *matrixmultiplication.Matrix) {
	rand.Seed(0)

	MatrixA := matrixmultiplication.NewMatrix(M, K1)
	for i := uint32(0); i < M; i++ {
		for j := uint32(0); j < K1; j++ {
			MatrixA.Data[j*M+i] = rand.Float32()
			//b.MatrixA.Data[j*b.X+i] = float32(j*b.X + i)
		}
	}

	MatrixB1 := matrixmultiplication.NewMatrix(K1, N1)
	for i := uint32(0); i < K1; i++ {
		for j := uint32(0); j < N1; j++ {
			MatrixB1.Data[j*K1+i] = rand.Float32()
			//b.MatrixB.Data[j*b.Z+i] = float32(j*b.Z + i)
		}
	}

	MatrixB2 := matrixmultiplication.NewMatrix(N1, N2)
	for i := uint32(0); i < N1; i++ {
		for j := uint32(0); j < N2; j++ {
			MatrixB2.Data[j*N1+i] = rand.Float32()
			//b.MatrixB.Data[j*b.Z+i] = float32(j*b.Z + i)
		}
	}

	return MatrixA, MatrixB1, MatrixB2
}

type Benchmark struct {
	driver        *driver.Driver
	context       *driver.Context
	gpus          []int
	queues        []*driver.CommandQueue
	M, N1, N2, K1 uint32

	h_MatrixA, h_MatrixB1, h_MatrixB2 *matrixmultiplication.Matrix
	d_MatrixC                         []driver.Ptr

	mm1       *mlp.Benchmark
	mm2       *mlp.Benchmark
	ChunkSize uint32

	comms []*mccl.Communicator
	res   []driver.Ptr
}

func NewBenchmark(driver *driver.Driver) *Benchmark {
	b := new(Benchmark)
	b.driver = driver
	b.context = driver.Init()
	b.driver.Run()
	b.mm1 = mlp.NewBenchmarkWithExistingContext(b.driver, b.context, "gemm")
	b.mm2 = mlp.NewBenchmarkWithExistingContext(b.driver, b.context, "A2A")
	b.ChunkSize = 4096 // need some reference here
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
	b.h_MatrixA, b.h_MatrixB1, b.h_MatrixB2 = initMem(b.M, b.K1, b.N1, b.N2)

	b.queues = make([]*driver.CommandQueue, len(b.gpus))
	b.d_MatrixC = make([]driver.Ptr, len(b.gpus)+1)

	b.mm1.SelectGPU(b.gpus)
	b.mm2.SelectGPU(b.gpus)

	for i := 0; i < len(b.gpus); i++ {
		b.driver.SelectGPU(b.context, i+1)
		b.res = append(b.res, b.driver.AllocateMemory(b.context, uint64(b.M*b.N2*4)))
	}
}

func (b *Benchmark) exec() {

	// for _, gpuID := range b.gpus {
	// 	_, _, b.d_MatrixC[gpuID] = b.mm1.ExecWithOutCopyBackInOneGpu1(b.h_MatrixA, b.h_MatrixB1, b.h_MatrixB2, gpuID, b.queues)
	// }

	// for _, q := range b.queues {
	// 	b.driver.DrainCommandQueue(q)
	// }

	for _, gpuID := range b.gpus {
		b.driver.SelectGPU(b.context, gpuID)
		b.d_MatrixC[gpuID] = b.driver.AllocateMemory(b.context,
			uint64(b.M*b.N1*4))
	}

	for i, gpuID := range b.gpus {
		_, _, c := b.mm2.ExecWithOutCopyBackInOneGpuFused(b.h_MatrixA, b.h_MatrixB1, b.h_MatrixB2, b.d_MatrixC[gpuID], b.res[i], gpuID, b.queues)
		b.d_MatrixC[gpuID] = c
	}

	for _, q := range b.queues {
		b.driver.DrainCommandQueue(q)
	}

	// datas := make([]driver.Ptr, len(b.gpus))
	// bufs := make([]driver.Ptr, len(b.gpus))
	// dataSize := uint32(b.M * b.N2)
	// // let's assume the buf size 1/8 of the total size
	// // b.ChunkSize = 8192
	// for i := 0; i < len(b.gpus); i++ {
	// 	b.driver.SelectGPU(b.context, i+1)

	// 	data := b.d_MatrixC[i+1]
	// 	datas[i] = data

	// 	buf := b.driver.AllocateMemory(b.context, uint64(b.ChunkSize*4))
	// 	bufs[i] = buf
	// }
	// fmt.Println("GEMM Finished at", b.driver.CurrentTime())
	// b.comms = mccl.CommInitAll((len(b.gpus)), b.driver, b.context, b.gpus)
	// b.res = mccl.AllToAll(b.driver, b.comms, datas, int(dataSize), int(b.ChunkSize))
}

func (b *Benchmark) Verify() {

}
