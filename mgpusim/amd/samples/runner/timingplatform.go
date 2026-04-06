package runner

import (
	"fmt"
	"log"
	"os"

	"github.com/sarchlab/akita/v4/mem/cache/writeback"
	memtraces "github.com/sarchlab/akita/v4/mem/trace"

	"github.com/sarchlab/akita/v4/analysis"
	"github.com/sarchlab/akita/v4/mem/mem"
	"github.com/sarchlab/akita/v4/mem/vm"
	"github.com/sarchlab/akita/v4/mem/vm/mmu"
	"github.com/sarchlab/akita/v4/monitoring"
	"github.com/sarchlab/akita/v4/noc/networking/nvlink"
	"github.com/sarchlab/akita/v4/sim"
	"github.com/sarchlab/akita/v4/tracing"
	"github.com/sarchlab/mgpusim/v4/amd/driver"
	"github.com/sarchlab/mgpusim/v4/amd/timing/cu"
)

// R9NanoPlatformBuilder can build a platform that equips R9Nano GPU.
type R9NanoPlatformBuilder struct {
	useParallelEngine                  bool
	debugISA                           bool
	traceVis                           bool
	traceVisStartTime, traceVisEndTime sim.VTimeInSec
	traceMem                           bool
	numGPU                             int
	numSAPerGPU                        int
	numCUPerSA                         int
	useMagicMemoryCopy                 bool
	log2PageSize                       uint64
	rootComplexID                      int

	engine               sim.Engine
	monitor              *monitoring.Monitor
	perfAnalysisFileName string
	perfAnalyzingPeriod  float64
	perfAnalyzer         *analysis.PerfAnalyzer
	visTracer            tracing.Tracer

	globalStorage *mem.Storage

	gpus []*GPU
}

// MakeR9NanoBuilder creates a EmuBuilder with default parameters.
func MakeR9NanoBuilder() R9NanoPlatformBuilder {
	b := R9NanoPlatformBuilder{
		numGPU:            4,
		numSAPerGPU:       33,
		numCUPerSA:        4,
		log2PageSize:      12,
		traceVisStartTime: -1,
		traceVisEndTime:   -1,
	}
	return b
}

// WithParallelEngine lets the EmuBuilder to use parallel engine.
func (b R9NanoPlatformBuilder) WithParallelEngine() R9NanoPlatformBuilder {
	b.useParallelEngine = true
	return b
}

// WithISADebugging enables ISA debugging in the simulation.
func (b R9NanoPlatformBuilder) WithISADebugging() R9NanoPlatformBuilder {
	b.debugISA = true
	return b
}

// WithVisTracing lets the platform to record traces for visualization purposes.
func (b R9NanoPlatformBuilder) WithVisTracing() R9NanoPlatformBuilder {
	b.traceVis = true

	return b
}

// WithPartialVisTracing lets the platform to record traces for visualization
// purposes. The trace will only be collected from the start time to the end
// time.
func (b R9NanoPlatformBuilder) WithPartialVisTracing(
	start, end sim.VTimeInSec,
) R9NanoPlatformBuilder {
	b.traceVis = true
	b.traceVisStartTime = start
	b.traceVisEndTime = end

	return b
}

// WithMemTracing lets the platform to trace memory operations.
func (b R9NanoPlatformBuilder) WithMemTracing() R9NanoPlatformBuilder {
	b.traceMem = true
	return b
}

// WithNumGPU sets the number of GPUs to build.
func (b R9NanoPlatformBuilder) WithNumGPU(n int) R9NanoPlatformBuilder {
	b.numGPU = n
	return b
}

// WithLog2PageSize sets the page size as a power of 2.
func (b R9NanoPlatformBuilder) WithLog2PageSize(
	n uint64,
) R9NanoPlatformBuilder {
	b.log2PageSize = n
	return b
}

// WithMonitor sets the monitor that is used to monitor the simulation
func (b R9NanoPlatformBuilder) WithMonitor(
	m *monitoring.Monitor,
) R9NanoPlatformBuilder {
	b.monitor = m
	return b
}

// WithPerfAnalyzer sets the trace that dumps the WithPerfAnalyzer levers.
func (b R9NanoPlatformBuilder) WithPerfAnalyzer(
	traceDirName string,
	tracePeriod float64,
) R9NanoPlatformBuilder {
	b.perfAnalysisFileName = traceDirName
	b.perfAnalyzingPeriod = tracePeriod
	return b
}

// WithMagicMemoryCopy uses global storage as memory components
func (b R9NanoPlatformBuilder) WithMagicMemoryCopy() R9NanoPlatformBuilder {
	b.useMagicMemoryCopy = true
	return b
}

// Build builds a platform with R9Nano GPUs.
func (b R9NanoPlatformBuilder) Build() *Platform {
	b.engine = b.createEngine()
	if b.monitor != nil {
		b.monitor.RegisterEngine(b.engine)
	}

	b.setupPerformanceAnalyzer()
	b.setupVisTracing()

	b.globalStorage = mem.NewStorage(uint64(1+b.numGPU) * 8 * mem.GB)

	mmuComponent, pageTable := b.createMMU(b.engine)

	gpuDriver := b.buildGPUDriver(pageTable)

	gpuBuilder := b.createGPUBuilder(b.engine, gpuDriver, mmuComponent)
	nvlinkConnector, switchID :=
		b.createConnection(b.engine, gpuDriver, mmuComponent)

	mmuComponent.MigrationServiceProvider = gpuDriver.GetPortByName("MMU").AsRemote()

	rdmaAddressTable := b.createRDMAAddrTable()
	pmcAddressTable := b.createPMCPageTable()

	b.createGPUs(
		switchID, nvlinkConnector,
		gpuBuilder, gpuDriver,
		rdmaAddressTable, pmcAddressTable)

	b.createNVLinkNetwork(nvlinkConnector)
	nvlinkConnector.EstablishRoute()

	allrops := make([]sim.Port, 0)

	for i := 0; i < b.numGPU; i++ {
		for l2 := range b.gpus[i].L2Caches {
			allrops = append(allrops, b.gpus[i].L2Caches[l2].(*writeback.Comp).ROP.ToOtherRopPort)
		}
	}

	for i := 0; i < b.numGPU; i++ {
		for l2 := range b.gpus[i].L2Caches {
			b.gpus[i].L2Caches[l2].(*writeback.Comp).ROP.LocalGPUId = i + 1
			b.gpus[i].L2Caches[l2].(*writeback.Comp).ROP.RopGlobalID = i*len(b.gpus[i].L2Caches) + l2
			b.gpus[i].L2Caches[l2].(*writeback.Comp).ROP.AllRops = allrops
			b.gpus[i].L2Caches[l2].(*writeback.Comp).ROP.NumGPUs = b.numGPU
		}
	}

	writeback.CollectivePrimsToMacroOps = make(map[writeback.CollectiveType][]writeback.MacroOp)
	writeback.CollectivePrimsToMacroOps = writeback.SynthesisCollectiveOps(b.numGPU)

	return &Platform{
		Engine: b.engine,
		Driver: gpuDriver,
		GPUs:   b.gpus,
	}
}

func (b R9NanoPlatformBuilder) createNVLinkNetwork(
	connector *nvlink.Connector,
) {
	for i := 1; i < b.numGPU; i++ {
		for j := i + 1; j < b.numGPU; j++ {
			connector.ConnectDevicesWithNVLink(i, j, 2)
		}
	}
}

func (b R9NanoPlatformBuilder) buildGPUDriver(
	pageTable vm.PageTable,
) *driver.Driver {
	gpuDriverBuilder := driver.MakeBuilder()
	if b.useMagicMemoryCopy {
		gpuDriverBuilder = gpuDriverBuilder.WithMagicMemoryCopyMiddleware()
	}
	gpuDriver := gpuDriverBuilder.
		WithEngine(b.engine).
		WithPageTable(pageTable).
		WithLog2PageSize(b.log2PageSize).
		WithGlobalStorage(b.globalStorage).
		WithD2HCycles(8500).
		WithH2DCycles(14500).
		Build("Driver")
	if b.visTracer != nil {
		tracing.CollectTrace(gpuDriver, b.visTracer)
	}

	if b.monitor != nil {
		b.monitor.RegisterComponent(gpuDriver)
	}

	if b.perfAnalyzer != nil {
		b.perfAnalyzer.RegisterComponent(gpuDriver)
	}

	// file, err := os.Create("driver_comm.csv")
	// if err != nil {
	// 	panic(err)
	// }
	// gpuDriver.GetPortByName("GPU").AcceptHook(
	// 	sim.NewPortMsgLogger(log.New(file, "", 0)))

	return gpuDriver
}

func (b *R9NanoPlatformBuilder) setupVisTracing() {
	if !b.traceVis {
		return
	}

	var backend tracing.TracerBackend
	switch *visTracerDB {
	case "sqlite":
		be := tracing.NewSQLiteTraceWriter(*visTracerDBFileName)
		be.Init()
		backend = be
	case "csv":
		be := tracing.NewCSVTraceWriter(*visTracerDBFileName)
		be.Init()
		backend = be
	case "mysql":
		be := tracing.NewMySQLTraceWriter()
		be.Init()
		backend = be
	default:
		panic(fmt.Sprintf(
			"Tracer database type must be [sqlite|csv|mysql]. "+
				"Provided value %s is not supported.",
			*visTracerDB))
	}

	visTracer := tracing.NewDBTracer(b.engine, backend)
	visTracer.SetTimeRange(b.traceVisStartTime, b.traceVisEndTime)

	b.visTracer = visTracer
}

func (b *R9NanoPlatformBuilder) setupPerformanceAnalyzer() {
	if b.perfAnalysisFileName != "" {
		b.perfAnalyzer = analysis.MakePerfAnalyzerBuilder().
			WithPeriod(sim.VTimeInSec(b.perfAnalyzingPeriod)).
			WithDBFilename(b.perfAnalysisFileName).
			WithEngine(b.engine).
			Build()
	}
}

func (b *R9NanoPlatformBuilder) createGPUs(
	switchID int,
	// pcieConnector *pcie.Connector,
	nvlinkConnector *nvlink.Connector,
	gpuBuilder R9NanoGPUBuilder,
	gpuDriver *driver.Driver,
	rdmaAddressTable *mem.BankedAddressPortMapper,
	pmcAddressTable *mem.BankedAddressPortMapper,
) {
	if b.numGPU == 4 {
		for i := 1; i < b.numGPU+1; i++ {
			// if i%2 == 1 {
			// 	lastSwitchID = pcieConnector.AddSwitch(rootComplexID)
			// }
			b.createGPU(i, gpuBuilder, gpuDriver,
				rdmaAddressTable, pmcAddressTable,
				nvlinkConnector, switchID)
		}
	} else if b.numGPU == 8 { // single node, 4 + 4, no extra switch
		for i := 1; i < b.numGPU+1; i++ {
			b.createGPU(i, gpuBuilder, gpuDriver,
				rdmaAddressTable, pmcAddressTable,
				nvlinkConnector, switchID)
		}

	} else if b.numGPU == 16 { // two switch
		for i := 1; i < 9; i++ {
			b.createGPU(i, gpuBuilder, gpuDriver,
				rdmaAddressTable, pmcAddressTable,
				nvlinkConnector, switchID)
		}

		switch2ID := nvlinkConnector.AddPCIeSwitch()
		nvlinkConnector.ConnectSwitchesWithPCIeLink(
			b.rootComplexID, switch2ID)
		for i := 9; i < b.numGPU+1; i++ {
			b.createGPU(i, gpuBuilder, gpuDriver,
				rdmaAddressTable, pmcAddressTable,
				nvlinkConnector, switch2ID)
		}

	} else { // four switch
		panic("not implemented")
	}
}

func (b R9NanoPlatformBuilder) createPMCPageTable() *mem.BankedAddressPortMapper {
	pmcAddressTable := new(mem.BankedAddressPortMapper)
	pmcAddressTable.BankSize = 8 * mem.GB
	pmcAddressTable.LowModules = append(pmcAddressTable.LowModules, "")
	return pmcAddressTable
}

func (b R9NanoPlatformBuilder) createRDMAAddrTable() *mem.BankedAddressPortMapper {
	rdmaAddressTable := new(mem.BankedAddressPortMapper)
	rdmaAddressTable.BankSize = 8 * mem.GB
	rdmaAddressTable.LowModules = append(rdmaAddressTable.LowModules, "")
	return rdmaAddressTable
}

// func (b R9NanoPlatformBuilder) createConnection(
// 	engine sim.Engine,
// 	gpuDriver *driver.Driver,
// 	mmuComponent *mmu.Comp,
// ) (*pcie.Connector, int) {
// 	//connection := sim.NewDirectConnection(engine)
// 	// connection := noc.NewFixedBandwidthConnection(32, engine, 1*sim.GHz)
// 	// connection.SrcBufferCapacity = 40960000
// 	pcieConnector := pcie.NewConnector().
// 		WithEngine(engine).
// 		WithVersion(4, 16).
// 		WithSwitchLatency(140)

// 	if b.visTracer != nil {
// 		pcieConnector = pcieConnector.WithVisTracer(b.visTracer)
// 	}

// 	pcieConnector.CreateNetwork("PCIe")
// 	rootComplexID := pcieConnector.AddRootComplex(
// 		[]sim.Port{
// 			gpuDriver.GetPortByName("GPU"),
// 			gpuDriver.GetPortByName("MMU"),
// 			mmuComponent.GetPortByName("Migration"),
// 			mmuComponent.GetPortByName("Top"),
// 		})
// 	return pcieConnector, rootComplexID
// }

func (b R9NanoPlatformBuilder) createConnection(
	engine sim.Engine,
	gpuDriver *driver.Driver,
	mmuComponent *mmu.Comp,
) (*nvlink.Connector, int) {
	connector := nvlink.NewConnector().
		WithEngine(engine).
		WithPCIeVersion(4, 16).
		WithPCIeSwitchLatency(280).
		WithNVLinkSwitchLatency(140).
		WithNVLinkVersion(3)
	connector.CreateNetwork("Network")

	//connection := sim.NewDirectConnection(engine)
	// connection := noc.NewFixedBandwidthConnection(32, engine, 1*sim.GHz)
	// connection.SrcBufferCapacity = 40960000
	// pcieConnector := pcie.NewConnector().
	// 	WithEngine(engine).
	// 	WithVersion(4, 16).
	// 	WithSwitchLatency(140)

	if b.visTracer != nil {
		connector = connector.WithVisTracer(b.visTracer)
	}

	// pcieConnector.CreateNetwork("PCIe")
	rootComplexID := connector.AddRootComplex(
		[]sim.Port{
			gpuDriver.GetPortByName("GPU"),
			gpuDriver.GetPortByName("MMU"),
			mmuComponent.GetPortByName("Migration"),
			mmuComponent.GetPortByName("Top"),
		})

	switch1ID := connector.AddPCIeSwitch()
	connector.ConnectSwitchesWithPCIeLink(
		rootComplexID, switch1ID)
	b.rootComplexID = rootComplexID
	return connector, switch1ID
}

func (b R9NanoPlatformBuilder) createEngine() sim.Engine {
	var engine sim.Engine

	if b.useParallelEngine {
		engine = sim.NewParallelEngine()
	} else {
		engine = sim.NewSerialEngine()
	}
	// engine.AcceptHook(sim.NewEventLogger(log.New(os.Stdout, "", 0)))

	return engine
}

func (b R9NanoPlatformBuilder) createMMU(
	engine sim.Engine,
) (*mmu.Comp, vm.PageTable) {
	pageTable := vm.NewPageTable(b.log2PageSize)
	mmuBuilder := mmu.MakeBuilder().
		WithEngine(engine).
		WithFreq(1 * sim.GHz).
		WithPageWalkingLatency(10).
		WithLog2PageSize(b.log2PageSize).
		WithPageTable(pageTable)

	mmuComponent := mmuBuilder.Build("MMU")

	if b.monitor != nil {
		b.monitor.RegisterComponent(mmuComponent)
	}

	return mmuComponent, pageTable
}

func (b *R9NanoPlatformBuilder) createGPUBuilder(
	engine sim.Engine,
	gpuDriver *driver.Driver,
	mmuComponent *mmu.Comp,
) R9NanoGPUBuilder {
	gpuBuilder := MakeR9NanoGPUBuilder().
		WithEngine(engine).
		WithMMU(mmuComponent).
		WithNumCUPerShaderArray(b.numCUPerSA).
		WithNumShaderArray(b.numSAPerGPU).
		WithNumMemoryBank(64).
		WithLog2MemoryBankInterleavingSize(7).
		WithLog2PageSize(b.log2PageSize).
		WithGlobalStorage(b.globalStorage)

	if b.monitor != nil {
		gpuBuilder = gpuBuilder.WithMonitor(b.monitor)
	}

	if b.perfAnalyzer != nil {
		gpuBuilder = gpuBuilder.WithPerfAnalyzer(b.perfAnalyzer)
	}

	if b.visTracer != nil {
		gpuBuilder = gpuBuilder.WithVisTracer(b.visTracer)
	}

	gpuBuilder = b.setMemTracer(gpuBuilder)
	gpuBuilder = b.setISADebugger(gpuBuilder)

	return gpuBuilder
}

func (b *R9NanoPlatformBuilder) setISADebugger(
	gpuBuilder R9NanoGPUBuilder,
) R9NanoGPUBuilder {
	if !b.debugISA {
		return gpuBuilder
	}

	gpuBuilder = gpuBuilder.WithISADebugging()
	return gpuBuilder
}

func (b *R9NanoPlatformBuilder) setMemTracer(
	gpuBuilder R9NanoGPUBuilder,
) R9NanoGPUBuilder {
	if !b.traceMem {
		return gpuBuilder
	}

	file, err := os.Create("mem.trace")
	if err != nil {
		panic(err)
	}
	logger := log.New(file, "", 0)
	memTracer := memtraces.NewTracer(logger, b.engine)
	gpuBuilder = gpuBuilder.WithMemTracer(memTracer)
	return gpuBuilder
}

func (b *R9NanoPlatformBuilder) createGPU(
	index int,
	gpuBuilder R9NanoGPUBuilder,
	gpuDriver *driver.Driver,
	rdmaAddressTable *mem.BankedAddressPortMapper,
	pmcAddressTable *mem.BankedAddressPortMapper,
	nvlinkConnector *nvlink.Connector,
	switchID int,
) *GPU {
	name := fmt.Sprintf("GPU[%d]", index)
	memAddrOffset := uint64(index) * 8 * mem.GB
	gpu := gpuBuilder.
		WithMemAddrOffset(memAddrOffset).
		Build(name, uint64(index))
	gpuDriver.RegisterGPU(
		gpu.Domain.GetPortByName("CommandProcessor"),
		driver.DeviceProperties{
			CUCount:  b.numCUPerSA * b.numSAPerGPU,
			DRAMSize: 8 * mem.GB,
		},
	)
	gpu.CommandProcessor.Driver = gpuDriver.GetPortByName("GPU")

	for computeU := range gpu.CUs {
		computeu := gpu.CUs[computeU]
		// cast to cu
		cunit, ok := computeu.(*cu.ComputeUnit)
		if !ok {
			log.Panicf("Expected compute unit to be of type *cu.ComputeUnit, got %T", computeu)
		}

		cunit.Scheduler.SetGPUIDForIssueScheduler(index)
	}

	b.configRDMAEngine(gpu, rdmaAddressTable)
	b.configPMC(gpu, gpuDriver, pmcAddressTable)

	nvlinkConnector.PlugInDevice(switchID, gpu.Domain.Ports())

	b.gpus = append(b.gpus, gpu)

	return gpu
}

func (b *R9NanoPlatformBuilder) configRDMAEngine(
	gpu *GPU,
	addrTable *mem.BankedAddressPortMapper,
) {
	gpu.RDMAEngine.RemoteRDMAAddressTable = addrTable
	addrTable.LowModules = append(
		addrTable.LowModules,
		gpu.RDMAEngine.ToOutside.AsRemote())
}

func (b *R9NanoPlatformBuilder) configPMC(
	gpu *GPU,
	gpuDriver *driver.Driver,
	addrTable *mem.BankedAddressPortMapper,
) {
	gpu.PMC.RemotePMCAddressTable = addrTable
	addrTable.LowModules = append(
		addrTable.LowModules,
		gpu.PMC.GetPortByName("Remote").AsRemote())
	gpuDriver.RemotePMCPorts = append(
		gpuDriver.RemotePMCPorts, gpu.PMC.GetPortByName("Remote"))
}
