package AllgatherInpace

import (
	"fmt"
	"math/rand"

	"github.com/sarchlab/mgpusim/v4/amd/benchmarks/amdappsdk/matrixmultiplication"
	"github.com/sarchlab/mgpusim/v4/amd/benchmarks/dnn/gemm"
	"github.com/sarchlab/mgpusim/v4/amd/benchmarks/mccl"
	"github.com/sarchlab/mgpusim/v4/amd/driver"
)

func initMem(NI, NJ, NK uint32) (*matrixmultiplication.Matrix, *matrixmultiplication.Matrix) {
	rand.Seed(0)

	MatrixA := matrixmultiplication.NewMatrix(NI, NK)
	for i := uint32(0); i < NI; i++ {
		for j := uint32(0); j < NK; j++ {
			MatrixA.Data[j*NI+i] = rand.Float32()
			//b.MatrixA.Data[j*b.X+i] = float32(j*b.X + i)
		}
	}

	MatrixB := matrixmultiplication.NewMatrix(NK, NJ)
	for i := uint32(0); i < NK; i++ {
		for j := uint32(0); j < NJ; j++ {
			MatrixB.Data[j*NK+i] = rand.Float32()
			//b.MatrixB.Data[j*b.Z+i] = float32(j*b.Z + i)
		}
	}
	return MatrixA, MatrixB
}

func initMemC(NI, NJ uint32) []float32 {
	MatrixC := make([]float32, NI*NJ)
	for i := uint32(0); i < NI; i++ {
		for j := uint32(0); j < NJ; j++ {
			MatrixC[j*NI+i] = float32(0)
		}
	}
	return MatrixC
}

type Benchmark struct {
	driver  *driver.Driver
	context *driver.Context
	gpus    []int
	queues  []*driver.CommandQueue
	M, N, K uint32

	h_MatrixC *matrixmultiplication.Matrix
	d_MatrixC []driver.Ptr

	mm        *gemm.Benchmark
	ChunkSize uint32

	comms []*mccl.Communicator
	res   []driver.Ptr
}

func NewBenchmark(driver *driver.Driver) *Benchmark {
	b := new(Benchmark)
	b.driver = driver
	b.context = driver.Init()
	b.driver.Run()
	b.mm = gemm.NewBenchmarkWithExistingContext(b.driver, b.context)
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
	// b.h_MatrixA, b.h_MatrixB = initMem(b.M, b.N, b.K)
	b.h_MatrixC = matrixmultiplication.NewMatrix(b.M, b.N)

	b.queues = make([]*driver.CommandQueue, len(b.gpus))
	b.d_MatrixC = make([]driver.Ptr, len(b.gpus)+1)

	b.mm.SelectGPU(b.gpus)
}

func (b *Benchmark) exec() {

	// for _, gpuID := range b.gpus {
	// 	_, _, d_MatrixC := b.mm.ExecWithOutCopyBackInOneGpu(b.h_MatrixA, b.h_MatrixB, gpuID, b.queues)
	// 	b.d_MatrixC[gpuID] = d_MatrixC
	// }

	// for _, q := range b.queues {
	// 	b.driver.DrainCommandQueue(q)
	// }

	for i := 0; i < len(b.gpus); i++ {
		b.driver.SelectGPU(b.context, b.gpus[i])
		b.d_MatrixC[b.gpus[i]] = b.driver.AllocateMemory(b.context, uint64(b.M*b.N*4))

		for j := uint32(0); j < b.M; j++ {
			for k := uint32(0); k < b.N; k++ {
				b.h_MatrixC.Data[k*b.M+j] = float32(i)
			}
		}

		b.driver.MemCopyH2D(b.context, b.d_MatrixC[b.gpus[i]], b.h_MatrixC.Data)
	}

	datas := make([]driver.Ptr, len(b.gpus))
	bufs := make([]driver.Ptr, len(b.gpus))
	dataSize := uint32(b.N * b.M)

	newDatas := make([]driver.Ptr, len(b.gpus))
	for i := 0; i < len(b.gpus); i++ {
		b.driver.SelectGPU(b.context, i+1)
		newDatas[i] = b.driver.AllocateMemory(b.context, uint64(dataSize*4*uint32(len(b.gpus))))
		// copy the data to the new buffer
		// offset := uint64(i) * uint64(dataSize*4)
		// b.driver.MemCopyD2D(b.context, driver.Ptr(uint64(newDatas[i])+offset), b.d_MatrixC[i+1], int(dataSize*4))
	}

	if len(b.gpus) == 4 {
		// b.ChunkSize = 128 * 1024 // smaller data finer chunking
		b.ChunkSize = 1024 * 1024 // 4MB, default in nccl
	} else if len(b.gpus) == 8 {
		b.ChunkSize = 1024 * 1024 // 4MB, default in nccl
	}
	fmt.Println("chunk size", b.ChunkSize)
	for i := 0; i < len(b.gpus); i++ {
		b.driver.SelectGPU(b.context, i+1)

		data := b.d_MatrixC[i+1]
		datas[i] = data

		buf := b.driver.AllocateMemory(b.context, uint64(b.ChunkSize*4))
		bufs[i] = buf
	}

	b.comms = mccl.CommInitAll((len(b.gpus)), b.driver, b.context, b.gpus)
	mccl.AllGather(b.driver, b.comms, newDatas, int(dataSize*4), int(b.ChunkSize))
}

func (b *Benchmark) Verify() {
	gpuNum := len(b.gpus)
	dataSize := uint32(b.N * b.M)
	for i := 0; i < gpuNum; i++ {
		tmp := make([]float32, uint64(dataSize*uint32(gpuNum)))
		b.driver.SelectGPU(b.context, i+1)
		b.driver.MemCopyD2H(b.context, tmp, b.res[i])
		for j := 0; j < int(dataSize*uint32(gpuNum)); j++ {
			fmt.Printf("%f, ", tmp[j])
		}
		fmt.Printf("\n")
	}
}
