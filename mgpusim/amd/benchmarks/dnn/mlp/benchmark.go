package mlp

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
	kernel2 *insts.HsaCo

	a, b1, b2, c1, c2, d            []float32
	d_outputFromGPU                 []float32
	da, db1, db2, dc1, dc2, dd, dd1 driver.Ptr
	M, K1, N1, N2                   int
	Alpha1, Beta1                   float32
	Alpha2, Beta2                   float32

	useUnifiedMemory bool
}

// NewBenchmark makes a new benchmark
func NewBenchmark(driver *driver.Driver) *Benchmark {
	b := new(Benchmark)
	b.driver = driver
	b.context = driver.Init()
	b.loadProgram()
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

//go:embed gemm.hsaco
var hsacoBytes []byte

//go:embed gemm_ar.hsaco
var ARhsacoBytes []byte

//go:embed gemm_ag.hsaco
var AGhsacoBytes []byte

//go:embed gemm_a2a.hsaco
var A2AhsacoBytes []byte

func (b *Benchmark) loadProgram() {
	b.kernel = kernels.LoadProgramFromMemory(hsacoBytes, "gemm")
	b.kernel2 = kernels.LoadProgramFromMemory(A2AhsacoBytes, "gemm")
	if b.kernel == nil {
		log.Panic("Failed to load kernel binary")
	}

	if b.kernel2 == nil {
		log.Panic("Failed to load kernel binary")
	}
}

func (b *Benchmark) loadProgramAR() {
	b.kernel = kernels.LoadProgramFromMemory(ARhsacoBytes, "gemm")
	if b.kernel == nil {
		log.Panic("Failed to load kernel binary")
	}
}

func (b *Benchmark) loadProgramAG() {
	b.kernel = kernels.LoadProgramFromMemory(AGhsacoBytes, "gemm")
	if b.kernel == nil {
		log.Panic("Failed to load kernel binary")
	}
}

func (b *Benchmark) loadProgramA2A() {
	b.kernel = kernels.LoadProgramFromMemory(A2AhsacoBytes, "gemm")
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
	b.a = make([]float32, b.M*b.K1)
	b.b1 = make([]float32, b.K1*b.N1)
	b.c1 = make([]float32, b.M*b.K1)

	b.b2 = make([]float32, b.N1*b.N2)
	b.c2 = make([]float32, b.M*b.N2)

	b.d_outputFromGPU = make([]float32, b.M*b.N2)

	// for i := 0; i < b.NI; i++ {
	// 	for j := 0; j < b.NK; j++ {
	// 		b.a[j*b.NI+i] = (float32(i*j) / float32(b.NI))
	// 	}
	// }
	// for i := 0; i < b.NK; i++ {
	// 	for j := 0; j < b.NJ; j++ {
	// 		b.b[j*b.NK+i] = (float32(i*j) / float32(b.NI))
	// 	}
	// }
	// for i := 0; i < b.NI; i++ {
	// 	for j := 0; j < b.NJ; j++ {
	// 		b.c[j*b.NI+i] = (float32(i*j) / float32(b.NI))
	// 	}
	// }
	for i := 0; i < b.M; i++ {
		for j := 0; j < b.K1; j++ {
			b.a[j*b.M+i] = (float32(i*j) / float32(b.M))
		}
	}
	for i := 0; i < b.K1; i++ {
		for j := 0; j < b.N1; j++ {
			b.b1[j*b.K1+i] = (float32(i*j) / float32(b.M))
		}
	}
	for i := 0; i < b.M; i++ {
		for j := 0; j < b.K1; j++ {
			b.c1[j*b.M+i] = (float32(i*j) / float32(b.M))
		}
	}
	for i := 0; i < b.N1; i++ {
		for j := 0; j < b.N2; j++ {
			b.b2[j*b.N1+i] = (float32(i*j) / float32(b.M))
		}
	}
	for i := 0; i < b.M; i++ {
		for j := 0; j < b.N2; j++ {
			b.c2[j*b.M+i] = (float32(i*j) / float32(b.M))
		}
	}

	if b.useUnifiedMemory {
		panic("Unified Memory is not supported")
	} else {
		b.da = b.driver.AllocateMemory(b.context,
			uint64(b.M*b.K1*4))
		b.db1 = b.driver.AllocateMemory(b.context,
			uint64(b.K1*b.N1*4))
		b.dc1 = b.driver.AllocateMemory(b.context,
			uint64(b.M*b.K1*4))
		b.db2 = b.driver.AllocateMemory(b.context,
			uint64(b.N1*b.N2*4))
		b.dc2 = b.driver.AllocateMemory(b.context,
			uint64(b.M*b.N2*4))
		b.dd = b.driver.AllocateMemory(b.context,
			uint64(b.M*b.N2*4))
		b.dd1 = b.driver.AllocateMemory(b.context,
			uint64(b.M*b.N2*4))
	}
}

func (b *Benchmark) exec() {
	b.driver.MemCopyH2D(b.context, b.da, b.a)
	b.driver.MemCopyH2D(b.context, b.db1, b.b1)
	b.driver.MemCopyH2D(b.context, b.dc1, b.c1)
	b.driver.MemCopyH2D(b.context, b.db2, b.b2)
	b.driver.MemCopyH2D(b.context, b.dc2, b.c2)

	localSize := [3]uint16{16, 16, 1}
	globalSizeX := uint32(((b.N1 + 16 - 1) / 16) * 16)
	globalSizeY := uint32((b.M + 16 - 1) / 16 * 16)
	globalSize := [3]uint32{globalSizeX, globalSizeY, 1}

	kernelArg1 := KernelArgs{
		M:       int32(b.M),
		N:       int32(b.N1),
		K:       int32(b.K1),
		Alpha:   b.Alpha1,
		Beta:    b.Beta1,
		A:       b.da,
		B:       b.db1,
		C:       b.dc1,
		D:       b.dd1,
		OffsetX: 0,
		OffsetY: 0,
		OffsetZ: 0,
	}
	b.driver.LaunchKernel(b.context, b.kernel,
		globalSize, localSize, &kernelArg1)

	kernelArg2 := KernelArgs{
		M:       int32(b.M),
		N:       int32(b.N2),
		K:       int32(b.N1),
		Alpha:   b.Alpha2,
		Beta:    b.Beta2,
		A:       b.dd1,
		B:       b.db2,
		C:       b.dc2,
		D:       b.dd,
		OffsetX: 0,
		OffsetY: 0,
		OffsetZ: 0,
	}

	localSize = [3]uint16{16, 16, 1}
	globalSizeX = uint32(((b.N2 + 16 - 1) / 16) * 16)
	globalSizeY = uint32((b.M + 16 - 1) / 16 * 16)
	globalSize = [3]uint32{globalSizeX, globalSizeY, 1}

	b.driver.LaunchKernel(b.context, b.kernel,
		globalSize, localSize, &kernelArg2)
	b.driver.MemCopyD2H(b.context, b.d_outputFromGPU, b.dd)
}

func (b *Benchmark) ExecWithOutCopyBackInOneGpu1(
	matrix_A_h *matrixmultiplication.Matrix,
	matrix_B1_h *matrixmultiplication.Matrix,
	matrix_B2_h *matrixmultiplication.Matrix,
	gpu_index int,
	cmd_queues []*driver.CommandQueue) (driver.Ptr, driver.Ptr, driver.Ptr) {

	if gpu_index < 1 || gpu_index > len(b.gpus) {
		log.Panicf("Invalid GPU index %d", gpu_index)
	}
	b.driver.SelectGPU(b.context, gpu_index)
	b.M = int(matrix_A_h.Width)
	b.K1 = int(matrix_A_h.Height)
	b.N1 = int(matrix_B1_h.Height)
	b.N2 = int(matrix_B2_h.Height)
	b.Alpha1 = 1
	b.Beta1 = 0
	b.Alpha2 = 1
	b.Beta2 = 0

	b.da = b.driver.AllocateMemory(b.context,
		uint64(b.M*b.K1*4))
	b.db1 = b.driver.AllocateMemory(b.context,
		uint64(b.K1*b.N1*4))
	b.dc1 = b.driver.AllocateMemory(b.context,
		uint64(b.M*b.N1*4))
	b.dd1 = b.driver.AllocateMemory(b.context,
		uint64(b.M*b.N1*4))

	b.c1 = make([]float32, b.M*b.N1)
	for i := 0; i < b.M; i++ {
		for j := 0; j < b.N1; j++ {
			b.c1[j*b.M+i] = (float32(i*j) / float32(b.M))
		}
	}
	b.c2 = make([]float32, b.M*b.N2)
	for i := 0; i < b.M; i++ {
		for j := 0; j < b.N2; j++ {
			b.c2[j*b.M+i] = (float32(i*j) / float32(b.M))
		}
	}

	b.driver.MemCopyH2D(b.context, b.da, matrix_A_h.Data)
	b.driver.MemCopyH2D(b.context, b.db1, matrix_B1_h.Data)
	b.driver.MemCopyH2D(b.context, b.dc1, b.c1)

	localSize := [3]uint16{16, 16, 1}
	globalSizeX := uint32(((b.N1 + 16 - 1) / 16) * 16)
	globalSizeY := uint32((b.M + 16 - 1) / 16 * 16)
	globalSize := [3]uint32{globalSizeX, globalSizeY, 1}

	kernelArg1 := KernelArgs{
		M:       int32(b.M),
		N:       int32(b.N1),
		K:       int32(b.K1),
		Alpha:   b.Alpha1,
		Beta:    b.Beta1,
		A:       b.da,
		B:       b.db1,
		C:       b.dc1,
		D:       b.dd1,
		OffsetX: 0,
		OffsetY: 0,
		OffsetZ: 0,
	}

	q := b.driver.CreateCommandQueue(b.context)
	cmd_queues[gpu_index-1] = q

	b.driver.EnqueueLaunchKernel(q, b.kernel, globalSize, localSize, &kernelArg1)

	// b.driver.LaunchKernel(b.context, b.kernel,
	// 	globalSize, localSize, &kernelArg)

	return b.da, b.da, b.dd1
}

func (b *Benchmark) ExecWithOutCopyBackInOneGpu2(
	matrix_A_h *matrixmultiplication.Matrix,
	matrix_B1_h *matrixmultiplication.Matrix,
	matrix_B2_h *matrixmultiplication.Matrix,
	inputMatrix driver.Ptr,
	gpu_index int,
	cmd_queues []*driver.CommandQueue) (driver.Ptr, driver.Ptr, driver.Ptr) {
	if gpu_index < 1 || gpu_index > len(b.gpus) {
		log.Panicf("Invalid GPU index %d", gpu_index)
	}
	b.driver.SelectGPU(b.context, gpu_index)
	b.M = int(matrix_A_h.Width)
	b.K1 = int(matrix_A_h.Height)
	b.N1 = int(matrix_B1_h.Height)
	b.N2 = int(matrix_B2_h.Height)
	b.Alpha1 = 1
	b.Beta1 = 0
	b.Alpha2 = 1
	b.Beta2 = 0

	b.db2 = b.driver.AllocateMemory(b.context,
		uint64(b.N1*b.N2*4))
	b.dc2 = b.driver.AllocateMemory(b.context,
		uint64(b.M*b.N2*4))
	b.dd = b.driver.AllocateMemory(b.context,
		uint64(b.M*b.N2*4))
	b.driver.MemCopyH2D(b.context, b.db2, matrix_B2_h.Data)
	b.driver.MemCopyH2D(b.context, b.dc2, b.c2)

	kernelArg2 := KernelArgs{
		M:       int32(b.M),
		N:       int32(b.N2),
		K:       int32(b.N1),
		Alpha:   b.Alpha2,
		Beta:    b.Beta2,
		A:       inputMatrix,
		B:       b.db2,
		C:       b.dc2,
		D:       b.dd,
		OffsetX: 0,
		OffsetY: 0,
		OffsetZ: 0,
	}

	localSize := [3]uint16{16, 16, 1}
	globalSizeX := uint32(((b.N1 + 16 - 1) / 16) * 16)
	globalSizeY := uint32((b.M + 16 - 1) / 16 * 16)
	globalSize := [3]uint32{globalSizeX, globalSizeY, 1}

	q := b.driver.CreateCommandQueue(b.context)
	cmd_queues[gpu_index-1] = q
	// q := b.queues[gpu_index-1]

	b.driver.EnqueueLaunchKernel(q, b.kernel, globalSize, localSize, &kernelArg2)

	// b.driver.LaunchKernel(b.context, b.kernel,
	// 	globalSize, localSize, &kernelArg)

	return b.da, b.da, b.dd
}

func (b *Benchmark) ExecWithOutCopyBackInOneGpuFused(
	matrix_A_h *matrixmultiplication.Matrix,
	matrix_B1_h *matrixmultiplication.Matrix,
	matrix_B2_h *matrixmultiplication.Matrix,
	inputMatrix driver.Ptr,
	res driver.Ptr,
	gpu_index int,
	cmd_queues []*driver.CommandQueue) (driver.Ptr, driver.Ptr, driver.Ptr) {
	if gpu_index < 1 || gpu_index > len(b.gpus) {
		log.Panicf("Invalid GPU index %d", gpu_index)
	}

	b.driver.SelectGPU(b.context, gpu_index)
	b.M = int(matrix_A_h.Width)
	b.K1 = int(matrix_A_h.Height)
	b.N1 = int(matrix_B1_h.Height)
	b.N2 = int(matrix_B2_h.Height)
	b.Alpha1 = 1
	b.Beta1 = 0
	b.Alpha2 = 1
	b.Beta2 = 0

	b.db2 = b.driver.AllocateMemory(b.context,
		uint64(b.N1*b.N2*4))
	b.dc2 = b.driver.AllocateMemory(b.context,
		uint64(b.M*b.N2*4))
	b.dd = b.driver.AllocateMemory(b.context,
		uint64(b.M*b.N2*4))
	b.driver.MemCopyH2D(b.context, b.db2, matrix_B2_h.Data)
	b.driver.MemCopyH2D(b.context, b.dc2, b.c2)

	kernelArg2 := KernelArgs{
		M:       int32(b.M),
		N:       int32(b.N2),
		K:       int32(b.N1),
		Alpha:   b.Alpha2,
		Beta:    b.Beta2,
		A:       inputMatrix,
		B:       b.db2,
		C:       b.dc2,
		D:       b.dd,
		OffsetX: 0,
		OffsetY: 0,
		OffsetZ: 0,
	}

	localSize := [3]uint16{16, 16, 1}
	globalSizeX := uint32(((b.N1 + 16 - 1) / 16) * 16)
	globalSizeY := uint32((b.M + 16 - 1) / 16 * 16)
	globalSize := [3]uint32{globalSizeX, globalSizeY, 1}

	q := b.driver.CreateCommandQueue(b.context)
	cmd_queues[gpu_index-1] = q
	// q := b.queues[gpu_index-1]

	// b.driver.EnqueueLaunchKernel(q, b.kernel, globalSize, localSize, &kernelArg2)
	b.kernel2 = kernels.LoadProgramFromMemory(A2AhsacoBytes, "gemm")
	if b.kernel2 == nil {
		log.Panic("Failed to load kernel binary")
	}

	b.driver.EnqueueLaunchKernelWithFusedComm(q, b.kernel2, globalSize, localSize, 256, res, b.dd, 0, 2, uint64(b.M*b.N2), &kernelArg2)

	resPage, found := b.driver.GetPageTable().Find(b.context.GetPID(), uint64(res))
	if !found {
		log.Panicf("Failed to find page table entry for %d", res)
	}

	ddPage, found := b.driver.GetPageTable().Find(q.Context.GetPID(), uint64(b.dd))
	if !found {
		log.Panicf("Failed to find page table entry for %d", b.dd)
	}

	fmt.Println("GPU:", gpu_index, "res phyAddr", resPage.PAddr, "dd phyAddr", ddPage.PAddr)

	// b.driver.LaunchKernel(b.context, b.kernel,
	// 	globalSize, localSize, &kernelArg)

	return b.da, b.da, b.dd
}

// Verify verifies
func (b *Benchmark) Verify() {
	b.cpuGemm()
	log.Printf("Passed!\n")
}

func (b *Benchmark) cpuGemm() {
	// write result to b.d
	b.d = make([]float32, b.M*b.N2)
	tmp := make([]float32, b.M*b.N1)
	for i := 0; i < b.M; i++ {
		for j := 0; j < b.N1; j++ {
			tmp[i*b.N1+j] = 0
			for k := 0; k < b.K1; k++ {
				tmp[i*b.N1+j] += b.a[k*b.M+i] * b.b1[j*b.K1+k]
			}
		}
	}
	for i := 0; i < b.M; i++ {
		for j := 0; j < b.N2; j++ {
			b.d[i*b.N2+j] = 0
			for k := 0; k < b.N1; k++ {
				b.d[i*b.N2+j] += tmp[i*b.N1+k] * b.b2[j*b.N1+k]
			}
		}
	}

	for i := 0; i < b.M*b.N2; i++ {
		if b.d[i]-b.d_outputFromGPU[i] > 0.01 {
			log.Panicf("Error: %f != %f\n", b.d[i], b.d_outputFromGPU[i])
		}
	}
}
