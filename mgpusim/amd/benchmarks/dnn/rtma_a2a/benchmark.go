package rtma_a2a

import (
	"fmt"
	"log"

	// "math"
	// "fmt"
	_ "embed"
	"math/rand"

	"github.com/sarchlab/mgpusim/v4/amd/benchmarks/amdappsdk/matrixmultiplication"
	"github.com/sarchlab/mgpusim/v4/amd/driver"
	"github.com/sarchlab/mgpusim/v4/amd/insts"
	"github.com/sarchlab/mgpusim/v4/amd/kernels"
)

// Kernel1Args list first set of kernel arguments
type KernelArgs struct {
	M, N, K                   int32
	Alpha, Beta               float32
	Padding                   int32
	A, B, C, D                driver.Ptr
	OffsetX, OffsetY, OffsetZ int32
}

// Benchmark defines a benchmark
type Benchmark struct {
	driver  *driver.Driver
	context *driver.Context
	gpus    []int
	queues  []*driver.CommandQueue
	kernel  *insts.HsaCo

	a, b, c, d      []float32
	c_outputFromGPU []float32
	da, db, dc, dd  driver.Ptr
	res             driver.Ptr // result buffer for comm
	NI, NJ, NK      int
	Alpha, Beta     float32

	useUnifiedMemory bool
}

// NewBenchmark makes a new benchmark
func NewBenchmark(driver *driver.Driver) *Benchmark {
	b := new(Benchmark)
	b.driver = driver
	b.context = driver.Init()
	// b.loadProgram()
	b.loadProgramAR()
	return b
}

func NewBenchmarkWithExistingContext(driver *driver.Driver, ctx *driver.Context, operation string) *Benchmark {
	b := new(Benchmark)
	b.driver = driver
	b.context = ctx
	switch operation {
	case "gemm":
		b.loadProgram()
	case "AR":
		b.loadProgramAR()
	case "AG":
		b.loadProgramAG()
	case "A2A":
		b.loadProgramA2A()
	default:
		b.loadProgram()
	}
	return b
}

// SelectGPU selects GPU
func (b *Benchmark) SelectGPU(gpus []int) {
	b.gpus = gpus
}

// SetUnifiedMemory uses Unified Memory
func (b *Benchmark) SetUnifiedMemory() {
	b.useUnifiedMemory = true
}

//go:embed empty_a2a.hsaco
var hsacoBytes []byte

//go:embed empty_a2a.hsaco
var ARhsacoBytes []byte

//go:embed empty_a2a.hsaco
var AGhsacoBytes []byte

//go:embed empty_a2a.hsaco
var A2AhsacoBytes []byte

func (b *Benchmark) loadProgram() {
	b.kernel = kernels.LoadProgramFromMemory(hsacoBytes, "copyKernel")
	if b.kernel == nil {
		log.Panic("Failed to load kernel binary")
	}
}

func (b *Benchmark) loadProgramAR() {
	b.kernel = kernels.LoadProgramFromMemory(ARhsacoBytes, "copyKernel")
	if b.kernel == nil {
		log.Panic("Failed to load kernel binary")
	}
}

func (b *Benchmark) loadProgramAG() {
	b.kernel = kernels.LoadProgramFromMemory(AGhsacoBytes, "copyKernel")
	if b.kernel == nil {
		log.Panic("Failed to load kernel binary")
	}
}

func (b *Benchmark) loadProgramA2A() {
	b.kernel = kernels.LoadProgramFromMemory(A2AhsacoBytes, "copyKernel")
	if b.kernel == nil {
		log.Panic("Failed to load kernel binary")
	}
}

// Run runs
func (b *Benchmark) Run() {
	for _, gpu := range b.gpus {
		b.driver.SelectGPU(b.context, gpu)
		b.queues = append(b.queues, b.driver.CreateCommandQueue(b.context))
	}

	b.initMem()
	b.exec()
}

func (b *Benchmark) initMem() {
	rand.Seed(1)
	b.a = make([]float32, b.NI*b.NK)
	b.b = make([]float32, b.NK*b.NJ)
	b.c = make([]float32, b.NI*b.NJ)
	b.c_outputFromGPU = make([]float32, b.NI*b.NJ)

	for i := 0; i < b.NI; i++ {
		for j := 0; j < b.NK; j++ {
			b.a[j*b.NI+i] = (float32(i*j) / float32(b.NI))
		}
	}
	for i := 0; i < b.NK; i++ {
		for j := 0; j < b.NJ; j++ {
			b.b[j*b.NK+i] = (float32(i*j) / float32(b.NI))
		}
	}
	for i := 0; i < b.NI; i++ {
		for j := 0; j < b.NJ; j++ {
			b.c[j*b.NI+i] = (float32(i*j) / float32(b.NI))
		}
	}

	if b.useUnifiedMemory {
		panic("Unified Memory is not supported")
	} else {
		b.da = b.driver.AllocateMemory(b.context,
			uint64(b.NI*b.NK*4))
		b.db = b.driver.AllocateMemory(b.context,
			uint64(b.NK*b.NJ*4))
		b.dc = b.driver.AllocateMemory(b.context,
			uint64(b.NI*b.NJ*4))
		b.dd = b.driver.AllocateMemory(b.context,
			uint64(b.NI*b.NJ*4))
	}
}

func (b *Benchmark) exec() {
	//YUAN: THIS IS FOR ONE GPU ONLY
	b.driver.MemCopyH2D(b.context, b.da, b.a)
	b.driver.MemCopyH2D(b.context, b.db, b.b)
	b.driver.MemCopyH2D(b.context, b.dc, b.c)
	b.driver.MemCopyH2D(b.context, b.dd, b.c)
	b.res = b.driver.AllocateMemory(b.context, uint64(b.NI*b.NJ*4*len(b.gpus)))

	localSize := [3]uint16{16, 16, 1}
	globalSizeX := uint32(((b.NJ-1)/16 + 1) * 16)
	globalSizeY := uint32(((b.NI-1)/16 + 1) * 16)
	globalSize := [3]uint32{globalSizeX, globalSizeY, 1}

	kernelArg := KernelArgs{
		M:     int32(b.NI),
		N:     int32(b.NJ),
		K:     int32(b.NK),
		Alpha: float32(b.Alpha),
		Beta:  float32(b.Beta),
		A:     b.da,
		B:     b.db,
		C:     b.dc,
		D:     b.dd,
	}
	// b.driver.LaunchKernel(b.context, b.kernel,
	// 	globalSize, localSize, &kernelArg)

	q := b.driver.CreateCommandQueue(b.context)
	b.driver.EnqueueLaunchKernelWithFusedComm(q, b.kernel, globalSize, localSize, 256, b.res, b.dd, 1, 1, uint64(b.NI*b.NJ), &kernelArg)
	b.driver.DrainCommandQueue(q)

	b.driver.MemCopyD2H(b.context, b.c_outputFromGPU, b.dd)
}

func (b *Benchmark) ExecWithOutCopyBackInOneGpu(
	matrix_A_h *matrixmultiplication.Matrix,
	matrix_B_h *matrixmultiplication.Matrix,
	gpu_index int,
	cmd_queues []*driver.CommandQueue) (driver.Ptr, driver.Ptr, driver.Ptr) {

	b.NI = int(matrix_A_h.Width) // A [I][K]

	b.NJ = int(matrix_B_h.Height) // B [K][J]

	b.NK = int(matrix_A_h.Height)

	b.Alpha = 1.0
	b.Beta = 1.0

	b.a = matrix_A_h.Data
	b.b = matrix_B_h.Data
	b.c = make([]float32, b.NI*b.NJ)

	b.driver.SelectGPU(b.context, gpu_index)
	b.da = b.driver.AllocateMemory(b.context, uint64(b.NI*b.NK*4))
	b.db = b.driver.AllocateMemory(b.context, uint64(b.NK*b.NJ*4))
	b.dc = b.driver.AllocateMemory(b.context, uint64(b.NI*b.NJ*4))
	b.dd = b.driver.AllocateMemory(b.context, uint64(b.NI*b.NJ*4))

	b.res = b.driver.AllocateMemory(b.context, uint64(b.NI*b.NJ*4*len(b.gpus)))

	b.driver.MemCopyH2D(b.context, b.da, b.a)
	b.driver.MemCopyH2D(b.context, b.db, b.b)
	b.driver.MemCopyH2D(b.context, b.dc, b.c)

	localSize := [3]uint16{16, 16, 1}
	globalSizeX := uint32(((b.NJ-1)/16 + 1) * 16)
	globalSizeY := uint32(((b.NI-1)/16 + 1) * 16)
	globalSize := [3]uint32{globalSizeX, globalSizeY, 1}

	kernelArg := KernelArgs{
		M:     int32(b.NI),
		N:     int32(b.NJ),
		K:     int32(b.NK),
		Alpha: b.Alpha,
		Beta:  b.Beta,
		A:     b.da,
		B:     b.db,
		C:     b.dc,
		D:     b.dd,
	}

	q := b.driver.CreateCommandQueue(b.context)
	cmd_queues[gpu_index-1] = q

	// b.driver.EnqueueLaunchKernelWithFusedComm(q, b.kernel, globalSize, localSize, 256, b.res, b.dd, 0, 1, &kernelArg)
	b.driver.EnqueueLaunchKernelWithFusedComm(q, b.kernel, globalSize, localSize, 256, b.res, b.dd, 0, 2, uint64(b.NI*b.NJ), &kernelArg)

	resPage, found := b.driver.GetPageTable().Find(b.context.GetPID(), uint64(b.res))
	if !found {
		log.Panicf("Failed to find page table entry for %d", b.res)
	}

	ddPage, found := b.driver.GetPageTable().Find(q.Context.GetPID(), uint64(b.dd))
	if !found {
		log.Panicf("Failed to find page table entry for %d", b.dd)
	}

	fmt.Println("GPU:", gpu_index, "res phyAddr", resPage.PAddr, "dd phyAddr", ddPage.PAddr)

	// b.driver.LaunchKernel(b.context, b.kernel,
	// 	globalSize, localSize, &kernelArg)

	return b.da, b.db, b.dd
}

// Verify verifies
func (b *Benchmark) Verify() {
	b.cpuGemm()

	for i := 0; i < b.NI; i++ {
		for j := 0; j < b.NJ; j++ {
			fmt.Println(b.c_outputFromGPU[i*b.NJ+j], b.c[i*b.NJ+j])
			if b.c_outputFromGPU[i*b.NJ+j]-b.c[i*b.NJ+j] > 0.1 {
				log.Panicf("Mismatch at %d, expected %f, but get %f",
					i*b.NJ+j,
					b.c_outputFromGPU[i*b.NJ+j],
					b.c[i*b.NJ+j])
			}
		}
	}

	log.Printf("Passed!\n")
}

func (b *Benchmark) cpuGemm() {
	for i := 0; i < b.NI; i++ {
		for j := 0; j < b.NJ; j++ {
			b.c[i*b.NJ+j] *= b.Beta
			for k := 0; k < b.NK; k++ {
				b.c[i*b.NJ+j] += b.Alpha * b.a[i*b.NK+k] * b.b[k*b.NJ+j]
			}
		}
	}
}
