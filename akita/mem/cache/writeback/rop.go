package writeback

import (
	"fmt"

	"github.com/sarchlab/akita/v4/mem/cache/writethrough"
	"github.com/sarchlab/akita/v4/mem/mem"
	"github.com/sarchlab/akita/v4/pipelining"
	"github.com/sarchlab/akita/v4/sim"
	"github.com/sarchlab/akita/v4/sim/directconnection"
)

type RopActionType int

const (
	AtomicAdd RopActionType = iota
	AtomicSub
	AtomicAnd
	AtomicOr
	AtomicXor
	AtomicSwap
)

type RopTransaction struct {
	sim.MsgMeta
	id     string
	action RopActionType

	// physical address here
	inputAddr1  uint64 //YUAN: store the inputStartAddr
	inputAddr2  uint64 // for atomic swap only
	outputAddr1 uint64 //YUAN: Store the outputStartAddr
	outputAddr2 uint64 // for atomic swap only

	// data
	dataRead1  uint64
	dataRead2  uint64 // for atomic swap only
	dataWrite1 uint64
	dataWrite2 uint64 // for atomic swap only

	carry         uint64
	totalElements uint64

	readreq  *mem.ReadReq
	readrsp  *mem.DataReadyRsp
	writereq *mem.WriteReq
}

type RopCollectiveTransaction struct {
	sim.MsgMeta
	RopTransaction

	StageID       int
	Rank          int // for address generation
	OriginalGPUId int

	UOp      uOp
	MOp      MacroOp
	CollType CollectiveType

	DataType    RopCollectiveDataType
	Payload     []byte
	PayloadAddr uint64
}

type RopDoorBell struct {
	sim.MsgMeta
	RopTransaction

	DataType      RopCollectiveDataType
	ElemNum       uint64
	Addr          uint64
	CollType      CollectiveType
	ProcessingID  uint64 // workitem id
	Stage         int
	OriginalGPUId int
	Payload       []byte // for remote write, we need to send the data to other ROP

	InputStartAddr  uint64 // for address generation
	OutputStartAddr uint64 // for address generation

	// for local
	LocalStage        int // this is the stage of Ops, when LocalStage == len(uOps), it means it finished
	ReadyForNextStage bool
}

func (t *RopDoorBell) Clone() sim.Msg {
	r := &RopDoorBell{
		RopTransaction: t.RopTransaction,
		DataType:       t.DataType,
		ElemNum:        t.ElemNum,
		Addr:           t.Addr,
		CollType:       t.CollType,
		ProcessingID:   t.ProcessingID,
		Stage:          t.Stage,
		LocalStage:     t.LocalStage,
	}
	r.ID = sim.GetIDGenerator().Generate()
	return r
}

func (t *RopDoorBell) Meta() *sim.MsgMeta {
	return &t.MsgMeta
}

func NewRopDoorBell(
	dataType uint16,
	elemNum uint64,
	addr uint64,
	collType uint16,
	processingID uint64,
	stage int,
	OriginalGPUID int,
) *RopDoorBell {
	dbell := &RopDoorBell{
		DataType:     RopCollectiveDataType(dataType),
		ElemNum:      elemNum,
		Addr:         addr,
		CollType:     CollectiveType(collType),
		ProcessingID: processingID,
	}
	dbell.ID = sim.GetIDGenerator().Generate()
	dbell.Stage = stage
	dbell.OriginalGPUId = OriginalGPUID
	return dbell
}

func (t *RopTransaction) TaskID() string {
	return t.id
}

type ROP struct {
	*sim.TickingComponent
	cache       *Comp
	bankID      int
	RopGlobalID int

	ALUpipeline           pipelining.Pipeline // latency pipeline
	baseLatencypipeline   pipelining.Pipeline // base latency pipeline, used to model data path latency
	baselatency           int
	pipelineWidth         int
	pipelineLatency       int
	MaxConcurrentDoorBell int

	postPipelineBuf sim.Buffer
	postBaselineBuf sim.Buffer

	RopCache *writethrough.Comp

	ToRopCache     sim.Port
	ToOtherRopPort sim.Port
	ToInternalPort sim.Port

	AllRops []sim.Port
	NumGPUs int

	conn              *directconnection.Comp
	connRopToRopCache *directconnection.Comp

	LocalGPUId int

	doorbellRegion   []*RopDoorBell     // name tells, contains msg
	decoderBuffer    map[string][][]uOp // we use this to hold the decoded msg. contains a sequence
	decodedDoorBell  []*RopDoorBell
	finishedDoorBell []*RopDoorBell

	commandBuffer         []*RopCollectiveTransaction
	readingBuffer         []*RopCollectiveTransaction
	writingBuffer         []*RopCollectiveTransaction
	payloadWriteingBuffer []*RopDoorBell
	barrierBuffer         []*RopDoorBell

	// Stats
	FinishedDoorBellCount int
}

func (r *ROP) IsIdle() bool {
	// if len(r.commandBuffer) == 0 && len(r.readingBuffer) == 0 && len(r.writingBUffer) == 0 &&
	// 	len(r.doorbellRegion) == 0 && len(r.finishedDoorBell) == 0 && len(r.decodedDoorBell) == 0 {
	// 	return true
	// }
	if len(r.commandBuffer) != 0 {
		return false
	}

	if len(r.readingBuffer) != 0 {
		return false
	}

	if len(r.writingBuffer) != 0 {
		return false
	}

	if len(r.doorbellRegion) != 0 {
		return false
	}

	if len(r.finishedDoorBell) != 0 {
		return false
	}

	if len(r.decodedDoorBell) != 0 {
		return false
	}

	if len(r.barrierBuffer) != 0 {
		return false
	}

	peek := r.ToInternalPort.PeekIncoming()
	if peek != nil {
		return false
	}

	return true
}

// receive a new doorbell from CP
// func (r *ROP) PushToCommandBuffer(msg *RopDoorBell) {
// 	fmt.Println("GPU ID", r.LocalGPUId, "ROP ID", r.RopGlobalID, "Processing ID", msg.ProcessingID, "Stage", msg.Stage)
// 	// r.doorbellRegion = append(r.doorbellRegion, msg)
// 	if !r.ToInternalPort.CanSend() {
// 		panic("ROP: ToInternalPort is full")
// 	}

// 	msg.Dst = r.ToInternalPort.AsRemote()
// 	err := r.ToInternalPort.Send(msg)
// 	if err != nil {
// 		panic(err)
// 	}
// }

func NewROP(cache *Comp, engine sim.Engine, bankID int) *ROP {
	rop := new(ROP)
	rop.cache = cache
	rop.bankID = bankID

	rop.baselatency = 25
	rop.pipelineWidth = 4
	rop.pipelineLatency = 3 * 4
	rop.MaxConcurrentDoorBell = 4

	rop.TickingComponent = sim.NewTickingComponent(cache.Name()+".ROP", engine, 1000*sim.MHz, rop)

	rop.postBaselineBuf = sim.NewBuffer("ROP.PostBaselineBuf", rop.pipelineWidth*rop.baselatency)
	rop.baseLatencypipeline = pipelining.MakeBuilder().
		WithNumStage(rop.baselatency).
		WithCyclePerStage(1).
		WithPipelineWidth(rop.pipelineWidth * 4).
		WithPostPipelineBuffer(rop.postBaselineBuf).
		Build(fmt.Sprintf("%s.ROP.BaseLatencyPipeline", cache.Name()))

	rop.postPipelineBuf = sim.NewBuffer("ROP.PostPipelineBuf", rop.pipelineWidth*rop.pipelineLatency)
	pipelineName := fmt.Sprintf("%s.ROP.ALUPipeline", cache.Name())
	rop.ALUpipeline = pipelining.MakeBuilder().
		WithNumStage(rop.pipelineLatency).
		WithPipelineWidth(1).
		WithPostPipelineBuffer(rop.postPipelineBuf).
		Build(pipelineName)

	builder := writethrough.NewBuilder().
		WithEngine(engine).
		WithFreq(rop.cache.Freq).
		WithBankLatency(10).
		WithNumBanks(1).
		WithLog2BlockSize(rop.cache.log2BlockSize).
		WithWayAssociativity(4).
		WithNumMSHREntry(16).
		WithTotalByteSize(1 * mem.KB)
	// connecting ROP cache to L2
	rop.RopCache = builder.Build(fmt.Sprintf("%s.Bank%d.ROP.Cache", cache.Name(), bankID))
	rop.conn = directconnection.MakeBuilder().
		WithEngine(engine).
		WithFreq(rop.cache.Freq).
		Build(rop.cache.Name() + ".L2ToROP")

	// for testing purpose let use a default setting like this
	// In simulation, ropCache should be connected to L2 cache and RDMA E via a lmf
	// lowModuleFinder := &mem.SinglePortMapper{
	// 	Port: rop.cache.ropPort.AsRemote(),
	// }
	// rop.RopCache.SetAddressToPortMapper(lowModuleFinder)
	// rop.conn.PlugIn(rop.RopCache.GetPortByName("Bottom"))
	// rop.conn.PlugIn(rop.cache.ropPort)

	rop.decoderBuffer = make(map[string][][]uOp)

	// connecting ROP to ROP cache
	rop.ToRopCache = sim.NewPort(rop, 16, 16, fmt.Sprintf("%s.ROP.ToRopCache", cache.Name()))
	rop.connRopToRopCache = directconnection.MakeBuilder().
		WithEngine(engine).
		WithFreq(rop.cache.Freq).
		Build(rop.cache.Name() + ".RopToRopCache")
	rop.connRopToRopCache.PlugIn(rop.ToRopCache)
	rop.connRopToRopCache.PlugIn(rop.RopCache.GetPortByName("Top"))

	rop.ToOtherRopPort = sim.NewPort(rop, 16, 16, fmt.Sprintf("%s.ROP.ToOtherRop", cache.Name()))
	rop.ToInternalPort = sim.NewPort(rop, 65536, 65536, fmt.Sprintf("%s.ROP.ToInternal", cache.Name()))
	return rop
}

// ModRop stages
// 1. receive doorbell from doorbell region x
// 2. decode the doorbell x
// 3.5 Read or write to cache
// 3.5. if it is a barrier, then we need to wait for the other ROP to finish, check it later
// 3.5. if it is a arithmetic, then we put it into the pipeline
// 4. Untill There is no uOps
// 5. send the data to other ROP

func (r *ROP) Tick() bool {

	madeProgress := false

	madeProgress = r.commitFinishedDoorBell() || madeProgress
	madeProgress = r.receiveStage() || madeProgress
	madeProgress = r.postArithPipelineStage() || madeProgress

	madeProgress = r.WriteStage() || madeProgress
	madeProgress = r.ReadStage() || madeProgress
	madeProgress = r.ALUpipeline.Tick() || madeProgress
	madeProgress = r.baseLatencypipeline.Tick() || madeProgress

	madeProgress = r.postBaseLatencyStage() || madeProgress
	madeProgress = r.FetchDoorbell() || madeProgress
	madeProgress = r.checkBarrier() || madeProgress

	madeProgress = r.uOpFetch() || madeProgress
	madeProgress = r.ReceiveDoorbellFromOtherRop() || madeProgress
	madeProgress = r.tickInternalPort() || madeProgress

	return madeProgress
}

func (r *ROP) findOtherROP(dbell *RopDoorBell) sim.Port {
	var nextRopId int
	switch dbell.CollType {
	case AllGather, AllReduce, ReduceScatter: // since we only support Ring for now
		perGPU := len(r.AllRops) / r.NumGPUs
		nextRopId = (r.RopGlobalID + perGPU) % len(r.AllRops)
	case AllToAll:
		perGPU := len(r.AllRops) / r.NumGPUs
		offset := (dbell.inputAddr1 + uint64(dbell.ProcessingID)*4) % ((0x200000000) / (uint64(r.NumGPUs)))
		nextGPU := (dbell.inputAddr1 + uint64(dbell.ProcessingID)*4) / ((0x200000000) / (uint64(r.NumGPUs)))

		perBatchElem := dbell.totalElements / uint64(r.NumGPUs)
		addr := (dbell.outputAddr1 + uint64(dbell.OriginalGPUId-1)*perBatchElem*4 + offset) % (0x200000000)
		localROPid := addr / (1 << 12) % (uint64(perGPU))
		nextRopId = int(nextGPU*uint64(perGPU)) + int(localROPid)
	}
	return r.AllRops[nextRopId]
}

// for FinishedDoorBell, we either send it to other ROP or it's just done
func (r *ROP) commitFinishedDoorBell() bool {
	if len(r.finishedDoorBell) == 0 {
		return false
	}

	if !r.ToOtherRopPort.CanSend() {
		return false
	}

	dbell := r.finishedDoorBell[0]

	if dbell.Stage >= len(CollectivePrimsToMacroOps[dbell.CollType])-1 {
		r.FinishedDoorBellCount++

		r.finishedDoorBell = r.finishedDoorBell[1:]
		// fmt.Println("ROP", r.RopGlobalID, "at", r.LocalGPUId, "Finished DoorBell", dbell.ID, "Stage", dbell.Stage, "Processing ID", dbell.ProcessingID)
		fmt.Println("Rop", dbell.ProcessingID, r.CurrentTime())
		return true
	}

	nextRopPort := r.findOtherROP(dbell)
	dbell.Stage++
	dbell.LocalStage = 0

	dbell.Src = r.ToOtherRopPort.AsRemote()
	dbell.Dst = nextRopPort.AsRemote()
	err := r.ToOtherRopPort.Send(dbell)
	if err != nil {
		panic(err)
	}
	r.finishedDoorBell = r.finishedDoorBell[1:]
	// fmt.Println("ROP", r.RopGlobalID, "at", r.LocalGPUId, "send doorbell to next ROP", "Stage", dbell.Stage)

	return true
}

// uOpFetch will fetch the uOp from the decoded buffer
// it put Read/write/Arithmetic
func (r *ROP) uOpFetch() bool {
	if len(r.decodedDoorBell) == 0 {
		return false
	}

	var dbell *RopDoorBell

	for i := range r.decodedDoorBell {
		if r.decodedDoorBell[i].ReadyForNextStage {
			dbell = r.decodedDoorBell[i]

			if dbell.LocalStage >= len(r.decoderBuffer[dbell.ID]) {
				r.finishedDoorBell = append(r.finishedDoorBell, dbell)
				r.decodedDoorBell = append(r.decodedDoorBell[:i], r.decodedDoorBell[i+1:]...)
				// fmt.Println("ROP", r.RopGlobalID, "at", r.LocalGPUId, "Finished DoorBell", dbell.ID, "Stage", dbell.Stage, "Processing ID", dbell.ProcessingID)
				delete(r.decoderBuffer, dbell.ID)
				return true
			}

			// check if the pipeline can accept the arith uOp
			for _, uOP := range r.decoderBuffer[dbell.ID][dbell.LocalStage] {
				if uOP == Add || uOP == Max || uOP == Min {
					if !r.ALUpipeline.CanAccept() {
						dbell = nil
					}
				}
			}

			if dbell != nil {
				break
			}
		}
	}

	if dbell == nil {
		return false
	}

	for _, uOp := range r.decoderBuffer[dbell.ID][dbell.LocalStage] {
		mOp := CollectivePrimsToMacroOps[dbell.CollType][dbell.Stage]
		switch uOp {
		case Read:
			read := &RopCollectiveTransaction{
				UOp:      uOp,
				MOp:      mOp,
				StageID:  dbell.Stage,
				Rank:     int(dbell.ProcessingID),
				DataType: dbell.DataType,
				CollType: dbell.CollType,
			}
			read.ID = dbell.ID
			read.inputAddr1 = dbell.InputStartAddr
			read.outputAddr1 = dbell.OutputStartAddr
			read.OriginalGPUId = dbell.OriginalGPUId
			read.totalElements = dbell.ElemNum
			r.commandBuffer = append(r.commandBuffer, read)

		case Write:
			write := &RopCollectiveTransaction{
				UOp:      uOp,
				MOp:      mOp,
				StageID:  dbell.Stage,
				Rank:     int(dbell.ProcessingID),
				DataType: dbell.DataType,
				Payload:  dbell.Payload,
				CollType: dbell.CollType,
			}
			write.ID = dbell.ID
			write.inputAddr1 = dbell.InputStartAddr
			write.outputAddr1 = dbell.OutputStartAddr
			write.OriginalGPUId = dbell.OriginalGPUId
			write.totalElements = dbell.ElemNum
			r.commandBuffer = append(r.commandBuffer, write)

		case Add, Max, Min:
			pipelineitem := &RopCollectiveTransaction{
				UOp:      uOp,
				MOp:      mOp,
				StageID:  dbell.Stage,
				Rank:     int(dbell.ProcessingID),
				DataType: dbell.DataType,
				CollType: dbell.CollType,
			}
			pipelineitem.ID = dbell.ID
			pipelineitem.OriginalGPUId = dbell.OriginalGPUId
			r.ALUpipeline.Accept(pipelineitem)

		case RemoteWrite:
			r.finishedDoorBell = append(r.finishedDoorBell, dbell)
			for i := range r.decodedDoorBell {
				if r.decodedDoorBell[i].ID == dbell.ID {
					r.decodedDoorBell = append(r.decodedDoorBell[:i], r.decodedDoorBell[i+1:]...)
					delete(r.decoderBuffer, dbell.ID)
					break
				}
			}

		case DepBarrier:
			if dbell.Stage == 1 && !r.LocalTileReady(dbell) {
				// fmt.Println("ROP", r.RopGlobalID, "at", r.LocalGPUId, "Waiting for LocalTileID", dbell.ProcessingID, "original GPU ID", dbell.OriginalGPUId)
				dbell.ReadyForNextStage = false
				dbell.LocalStage++
				r.barrierBuffer = append(r.barrierBuffer, dbell)
				r.wfSignedWanted(dbell.ProcessingID)
				// dbell.LocalStage++
				// return true
				return true
			} else {
				// fmt.Println("ROP", r.RopGlobalID, "at", r.LocalGPUId, "LocalTileID", dbell.ProcessingID, "original GPU ID", dbell.OriginalGPUId, "is ready")
				dbell.ReadyForNextStage = true
				dbell.LocalStage++
				return true
			}

		default:
			panic("Unknown uOp")
		}
	}

	dbell.ReadyForNextStage = false
	dbell.LocalStage++
	return true
}

func (r *ROP) LocalTileReady(dbell *RopDoorBell) bool {
	// We have to know the data layout, for now since our GPUs are homogeneous,
	// it's easy to know the LocalTileID
	return r.wfAlreadySignUp(dbell.ProcessingID)
}

// receive a new doorbell from other ROP
func (r *ROP) ReceiveDoorbellFromOtherRop() bool {
	m := r.ToOtherRopPort.PeekIncoming()
	if m == nil {
		return false
	}

	// if len(r.decodedDoorBell) >= r.MaxConcurrentDoorBell {
	// 	return false
	// }

	switch msg := m.(type) {
	case *RopDoorBell:
		// r.DecodeDoorbell(msg)
		r.doorbellRegion = append(r.doorbellRegion, msg)
		r.ToOtherRopPort.RetrieveIncoming()
		return true
	default:
		panic("Unknown message type")
	}
}

func (r *ROP) tickInternalPort() bool {
	m := r.ToInternalPort.PeekIncoming()
	if m == nil {
		return false
	}

	// if len(r.decodedDoorBell) >= r.MaxConcurrentDoorBell {
	// 	return false
	// }

	if len(r.doorbellRegion) >= r.MaxConcurrentDoorBell {
		return false
	}

	switch msg := m.(type) {
	case *RopDoorBell:
		// r.DecodeDoorbell(msg)
		// fmt.Println("GPU ID", r.LocalGPUId, "ROP ID", r.RopGlobalID, "Processing ID", msg.ProcessingID, "Stage", msg.Stage)
		r.doorbellRegion = append(r.doorbellRegion, msg)
		r.ToInternalPort.RetrieveIncoming()
		return true
	default:
		panic("Unknown message type")
	}
}

// decode a doorbell and store the decoded MOp, uOp into the decodedBufer
func (r *ROP) DecodeDoorbell(dbell *RopDoorBell) {
	r.decoderBuffer[dbell.ID] = make([][]uOp, 0)
	currStage := dbell.Stage
	currMacroOp := CollectivePrimsToMacroOps[dbell.CollType][currStage]

	uOps := MacroOpsToUops[currMacroOp]
	if uOps == nil {
		panic("no uOps found")
	}
	uOps = append([][]uOp{{Write}}, uOps...)
	r.decoderBuffer[dbell.ID] = uOps

	dbell.LocalStage = 0
	dbell.ReadyForNextStage = true
	r.decodedDoorBell = append(r.decodedDoorBell, dbell)
}

// pipe the doorbells from doorbell region to command buffer
func (r *ROP) FetchDoorbell() bool {
	if len(r.doorbellRegion) == 0 {
		return false
	}

	if len(r.decodedDoorBell) > r.MaxConcurrentDoorBell {
		return true
	}

	if !r.baseLatencypipeline.CanAccept() {
		return true
	}

	dbell := r.doorbellRegion[0]

	// r.DecodeDoorbell(dbell)
	r.baseLatencypipeline.Accept(dbell)

	r.doorbellRegion = r.doorbellRegion[1:]
	return true
}

func (r *ROP) postBaseLatencyStage() bool {
	trans := r.postBaselineBuf.Peek()
	if trans == nil {
		return false
	}

	if !r.ToRopCache.CanSend() {
		return false
	}

	if len(r.decodedDoorBell) >= r.MaxConcurrentDoorBell {
		return false
	}

	transRop, ok := trans.(*RopDoorBell)

	if !ok {
		panic("never")
	}

	r.DecodeDoorbell(transRop)

	r.postBaselineBuf.Pop()
	// r.writingBUffer = append(r.writingBUffer, transRop)
	return true
}

func (r *ROP) AddressGeneration(ropTrans *RopCollectiveTransaction) uint64 {
	if ropTrans == nil {
		panic("dbell is nil")
	}

	switch ropTrans.CollType {
	case AllGather, AllReduce, ReduceScatter:
		switch ropTrans.UOp {
		case Read:
			// doorbel region address
			if ropTrans.PayloadAddr != 0 {
				return ropTrans.PayloadAddr
			}
			return (ropTrans.inputAddr1+uint64(ropTrans.Rank)*4)%(0x200000000) + (uint64(r.LocalGPUId))*0x200000000
		case Write:
			return (ropTrans.outputAddr1+uint64(ropTrans.Rank)*4)%(0x200000000) + (uint64(r.LocalGPUId))*0x200000000
		default:
			panic("Wrong! save the turtles!")
		}
	case AllToAll:
		switch ropTrans.UOp {
		case Read:
			return (ropTrans.inputAddr1+uint64(ropTrans.Rank)*4)%(0x200000000) + (uint64(r.LocalGPUId))*0x200000000
		case Write:
			offset := (ropTrans.inputAddr1 + uint64(ropTrans.Rank)*4) % (0x200000000) % ((0x200000000) / (uint64(r.NumGPUs)))
			perBatchElem := ropTrans.totalElements / uint64(r.NumGPUs)
			return (ropTrans.outputAddr1+uint64(ropTrans.OriginalGPUId)*perBatchElem*4+offset)%(0x200000000) + (uint64(r.LocalGPUId))*0x200000000
		default:
			panic("Wrong! save the turtles!")
		}
	default:
		panic("Wrong! save the turtles!")
	}
}

func (r *ROP) ReadStage() bool {
	if len(r.commandBuffer) == 0 {
		return false
	}

	if r.commandBuffer[0].UOp != Read {
		return false
	}

	if !r.ToRopCache.CanSend() {
		return false
	}

	// if len(r.readingBuffer)+len(r.writingBUffer) >= r.pipelineWidth {
	// 	return false
	// }

	RopTransaction := r.commandBuffer[0]
	offset := RopTransaction.inputAddr1 & ((1 << r.cache.log2BlockSize) - 1)

	address := r.AddressGeneration(RopTransaction)

	readToCache := mem.ReadReqBuilder{}.
		WithAddress(address).
		WithByteSize(1<<r.cache.log2BlockSize - offset).
		WithPID(1).
		WithSrc(r.ToRopCache.AsRemote()).
		WithDst(r.RopCache.GetPortByName("Top").AsRemote()).
		Build()
	readToCache.ID = RopTransaction.ID
	err := r.ToRopCache.Send(readToCache)
	if err != nil {
		panic(err)
	}

	RopTransaction.readreq = readToCache
	r.readingBuffer = append(r.readingBuffer, RopTransaction)
	r.commandBuffer = r.commandBuffer[1:]
	return true
}

func (r *ROP) WriteStage() bool {
	if len(r.commandBuffer) == 0 {
		return false
	}

	if r.commandBuffer[0].UOp != Write {
		return false
	}

	if !r.ToRopCache.CanSend() {
		return false
	}

	RopTransaction := r.commandBuffer[0]

	// var dbell *RopDoorBell
	// for i := range r.decodedDoorBell {
	// 	if r.decodedDoorBell[i].ID == RopTransaction.ID {
	// 		dbell = r.decodedDoorBell[i]
	// 		break
	// 	}
	// }
	// if dbell.LocalStage != 0 {
	// 	if len(r.writingBUffer) >= r.pipelineWidth {
	// 		return false
	// 	}
	// }

	address := r.AddressGeneration(RopTransaction)

	writeToCache := mem.WriteReqBuilder{}.
		WithAddress(address).
		WithPID(1).
		WithData(RopTransaction.Payload).
		WithSrc(r.ToRopCache.AsRemote()).
		WithDst(r.RopCache.GetPortByName("Top").AsRemote()).
		Build()

	// fmt.Printf("Send Address %x, Original Addr %x, Original GPU ID %d, This GPU ID %d\n", address, RopTransaction.outputAddr1, RopTransaction.OriginalGPUId, r.LocalGPUId)
	writeToCache.ID = RopTransaction.ID
	err := r.ToRopCache.Send(writeToCache)
	if err != nil {
		panic(err)
	}

	RopTransaction.writereq = writeToCache
	r.writingBuffer = append(r.writingBuffer, RopTransaction)
	r.commandBuffer = r.commandBuffer[1:]
	return true
}

func (r *ROP) receiveStage() bool {
	msg := r.ToRopCache.PeekIncoming()
	if msg == nil {
		return false
	}

	// rsp := msg.(*mem.DataReadyRsp)
	switch rsp := msg.(type) {
	case *mem.DataReadyRsp:
		tmp := r.readingBuffer[:0]
		for _, trans := range r.readingBuffer {
			if trans.readreq.ID == rsp.RespondTo {
				trans.readrsp = rsp
				// r.pipeline.Accept(trans)

				for dbell := range r.decodedDoorBell {
					if r.decodedDoorBell[dbell].ID == rsp.RespondTo {
						r.decodedDoorBell[dbell].ReadyForNextStage = true
						r.decodedDoorBell[dbell].Payload = rsp.Data
					}
				}

			} else {
				tmp = append(tmp, trans)
			}
		}
		r.readingBuffer = tmp
	case *mem.WriteDoneRsp:
		tmp := r.writingBuffer[:0]

		for _, trans := range r.writingBuffer {
			if trans.writereq.ID == rsp.RespondTo {

				for dbell := range r.decodedDoorBell {
					if r.decodedDoorBell[dbell].ID == rsp.RespondTo {
						// fmt.Println("WriteDONe", rsp.RespondTo, "ROP ID", r.RopGlobalID, "at", r.LocalGPUId, "Stage", r.decodedDoorBell[dbell].Stage, "elementID", r.decodedDoorBell[dbell].ProcessingID)
						r.decodedDoorBell[dbell].ReadyForNextStage = true
					}
				}

			} else {
				tmp = append(tmp, trans)
			}
		}
		r.writingBuffer = tmp

		for _, dbell := range r.decodedDoorBell {
			if dbell.ID == rsp.RespondTo {
				// fmt.Println("ROP", r.RopGlobalID, "at", r.LocalGPUId, "WriteDoneRsp", rsp.RespondTo, "Stage", dbell.Stage, "Processing ID", dbell.ProcessingID)
				dbell.ReadyForNextStage = true
			}
		}
	}

	r.ToRopCache.RetrieveIncoming()

	return true
}

func (r *ROP) postArithPipelineStage() bool {
	trans := r.postPipelineBuf.Peek()
	if trans == nil {
		return false
	}

	transRop, ok := trans.(*RopCollectiveTransaction)

	if !ok {
		panic("never")
	}

	for dbell := range r.decodedDoorBell {
		if r.decodedDoorBell[dbell].ID == transRop.ID {
			r.decodedDoorBell[dbell].ReadyForNextStage = true
		}
	}

	r.postPipelineBuf.Pop()
	// r.writingBUffer = append(r.writingBUffer, transRop)
	return true
}

func (r *ROP) checkBarrier() bool {
	if len(r.barrierBuffer) == 0 {
		return false
	}

	dbell := r.barrierBuffer[0]

	if r.LocalTileReady(dbell) {
		dbell.ReadyForNextStage = true
		for i := range r.decodedDoorBell {
			if r.decodedDoorBell[i].ID == dbell.ID {
				r.decodedDoorBell[i].ReadyForNextStage = true
				r.barrierBuffer = r.barrierBuffer[1:]
				return true
			}
		}
	}

	return true
}

// func (r *ROP) WriteStage() bool {
// 	trans := r.postPipelineBuf.Peek()
// 	if trans == nil {
// 		return false
// 	}

// 	if !r.ToRopCache.CanSend() {
// 		return false
// 	}

// 	done := false

// 	transRop, ok := trans.(*RopTransaction)
// 	if !ok {
// 		panic("never")
// 	}
// 	switch trans.(*RopTransaction).action {
// 	case AtomicAdd:
// 		done = r.finalizeAtomicAdd(transRop)
// 	default:
// 		panic("Wrong! save the turtles!")
// 	}

// 	if done {
// 		r.postPipelineBuf.Pop()
// 		r.writingBUffer = append(r.writingBUffer, transRop)
// 		return true
// 	}

// 	return false
// }

func (r *ROP) finalizeAtomicAdd(trans *RopTransaction) bool {
	data := trans.readrsp.Data

	// TODO: perform atomic add here but for now just write back the data
	dirtyMask := make([]bool, len(data))
	for i := range dirtyMask {
		dirtyMask[i] = true
	}

	writeReq := mem.WriteReqBuilder{}.
		WithSrc(r.ToRopCache.AsRemote()).
		WithDst(r.RopCache.GetPortByName("Top").AsRemote()).
		WithAddress(trans.outputAddr1).
		WithPID(1).
		WithData(data).
		WithDirtyMask(dirtyMask).
		Build()

	err := r.ToRopCache.Send(writeReq)
	if err != nil {
		panic(err)
	}

	trans.writereq = writeReq

	return true
}

func (r *ROP) wfAlreadySignUp(id uint64) bool {
	return WfSignUp.CheckWfSignUp(r.LocalGPUId, id)
}

func (r *ROP) wfSignedWanted(id uint64) {
	WfSignUp.SignUpWanted(r.LocalGPUId, id)
}
