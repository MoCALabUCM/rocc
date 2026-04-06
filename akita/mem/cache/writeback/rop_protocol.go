package writeback

import (
	"fmt"
	"sync"
)

type uOp int

const (
	Read uOp = iota
	Write
	// Arithmetic
	Add
	Max
	Min
	// Remote, inter-GPU
	RemoteWrite
	DepBarrier
)

// ccl primitives
type MacroOp int

const (
	Copy MacroOp = iota
	RCopy
	DoubleCopy
	LReduce
	RReduce
	ReduceCopy
	Forward
)

// ccl types
type CollectiveType int

const (
	// ring
	AllReduce CollectiveType = iota
	AllGather
	AllToAll
	ReduceScatter
	BCast
)

var collectiveTypes = []CollectiveType{
	AllReduce,
	AllGather,
	AllToAll,
	// not implemented yet
	// ReduceScatter,
	// BCast,
}

type RopCollectiveDataType uint

const (
	f32 RopCollectiveDataType = iota // we only support f32 for now :<
	f16
)

// A Mapping between MacroOps and uOps
// There is an extra Write uOp since we have to write the pload to Memory first
// The reason why there is a read Op is because we have to read the pload from Memory first
// The DepBarrier will wait until teh depended write is done.
var MacroOpsToUops = map[MacroOp][][]uOp{
	Copy:       {{Read}, {Write}},
	RCopy:      {{Read}, {RemoteWrite}},
	DoubleCopy: {{Read}, {Write, RemoteWrite}},
	LReduce:    {{DepBarrier}, {Add}, {Write}}, // Dep only needed when Stage == 1, we dont need to simulate read, since we assume it can happen in parallel
	RReduce:    {{DepBarrier}, {Add}, {RemoteWrite}},
	ReduceCopy: {{DepBarrier}, {Add}, {Write, RemoteWrite}},
	Forward:    {{Read, RemoteWrite}},
}

// A Mapping between CollectivePrims and MacroOps
// This only works when the number of GPUs is 4
// var CollectivePrimsToMacroOps = map[CollectiveType][]MacroOp{
// 	AllGather: {DoubleCopy, DoubleCopy, DoubleCopy, Copy},
// 	AllReduce: {RCopy, RReduce, RReduce, ReduceCopy, DoubleCopy, DoubleCopy, Copy},
// 	AllToAll:  {RCopy, Copy},
// }

// use this to generate the macro ops for a given collective type
// with different number of GPUs
func SynthesisCollectiveOps(numGPUs int) map[CollectiveType][]MacroOp {
	collectivePrimsToMacroOps := make(map[CollectiveType][]MacroOp)

	for _, collectiveType := range collectiveTypes {
		macroOps := make([]MacroOp, 0)

		switch collectiveType {
		case AllGather:
			macroOps = append(macroOps, Copy)
			for i := 0; i < numGPUs-1; i++ {
				macroOps = append(macroOps, DoubleCopy)
			}
			macroOps = append(macroOps, Copy)
		case AllReduce:
			macroOps = append(macroOps, RCopy)
			for i := 0; i < numGPUs-1; i++ {
				macroOps = append(macroOps, RReduce)
			}
			macroOps = append(macroOps, ReduceCopy)
			for i := 0; i < numGPUs-1; i++ {
				macroOps = append(macroOps, DoubleCopy)
			}
			macroOps = append(macroOps, Copy)
		case AllToAll:
			macroOps = append(macroOps, RCopy)
			macroOps = append(macroOps, Copy)
		case ReduceScatter:
			panic("Not implemented")
		default:
			panic(fmt.Sprintf("Unknown collective type: %d", collectiveType))
		}

		collectivePrimsToMacroOps[collectiveType] = macroOps
	}

	return collectivePrimsToMacroOps
}

var CollectivePrimsToMacroOps map[CollectiveType][]MacroOp

type CclAlgo int

const (
	// AllReduce, AllGather, ReduceScatter
	Ring CclAlgo = iota
	RecursiveDoubling
	RecursiveHalving

	// AllToAll
	Scatter
	Pairwise
)

type WfSignUpStruct struct {
	mu       sync.Mutex
	WfSignUp map[int][]uint64
	wfWanted map[int][]uint64
}

func (w *WfSignUpStruct) UpdateWfSignUp(GPUID int, WfID uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.WfSignUp == nil {
		w.WfSignUp = make(map[int][]uint64)
	}
	if _, ok := w.WfSignUp[GPUID]; !ok {
		w.WfSignUp[GPUID] = make([]uint64, 0)
	}
	w.WfSignUp[GPUID] = append(w.WfSignUp[GPUID], WfID)
}

func (w *WfSignUpStruct) CheckWfSignUp(GPUID int, WfID uint64) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.WfSignUp == nil {
		return false
	}
	if _, ok := w.WfSignUp[GPUID]; !ok {
		return false
	}
	for _, id := range w.WfSignUp[GPUID] {
		if id == WfID {
			return true
		}
	}

	if w.wfWanted != nil {
		tmp := w.wfWanted[GPUID][:0]
		if _, ok := w.wfWanted[GPUID]; ok {
			for _, id := range w.wfWanted[GPUID] {
				if id != WfID {
					tmp = append(tmp, id)
				}
			}
		}
		w.wfWanted[GPUID] = tmp
	}

	return false
}

// add a wanted wavefront to the list
func (w *WfSignUpStruct) SignUpWanted(GPUID int, WfID uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.wfWanted == nil {
		w.wfWanted = make(map[int][]uint64)
	}

	if _, ok := w.wfWanted[GPUID]; !ok {
		w.wfWanted[GPUID] = make([]uint64, 0)
	}

	for _, id := range w.wfWanted[GPUID] {
		if id == WfID {
			// already wanted
			return
		}
	}
	w.wfWanted[GPUID] = append(w.wfWanted[GPUID], WfID)
}

func (w *WfSignUpStruct) CheckWanted(GPUID int, WfID uint64) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.wfWanted == nil {
		return false
	}
	if _, ok := w.wfWanted[GPUID]; !ok {
		return false
	}
	for _, id := range w.wfWanted[GPUID] {
		if id == WfID {
			return true
		}
	}
	return false
}

// init a WfSignUpStruct
var WfSignUp = &WfSignUpStruct{
	WfSignUp: make(map[int][]uint64),
	wfWanted: make(map[int][]uint64),
}
