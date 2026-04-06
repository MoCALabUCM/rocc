package cu

import (
	"github.com/sarchlab/akita/v4/mem/cache/writeback"
	"github.com/sarchlab/mgpusim/v4/amd/timing/wavefront"
)

// An IssueArbiter decides which wavefront can issue instruction
type IssueArbiter struct {
	lastSIMDID int
	ThisGPUID  int
}

// NewIssueArbiter returns a newly created IssueArbiter
func NewIssueArbiter() *IssueArbiter {
	a := new(IssueArbiter)
	a.lastSIMDID = 0
	return a
}

// Arbitrate will take a round-robin fashion at SIMD level. For wavefronts
// in each SIMD, oldest first.
func (a *IssueArbiter) Arbitrate(
	wfPools []*WavefrontPool,
) []*wavefront.Wavefront {
	if a.isAllWfPoolsEmpty(wfPools) {
		return []*wavefront.Wavefront{}
	}

	wfToIssue := make([]*wavefront.Wavefront, 0)

	// First, try to issue prioritized wavefronts
	for i := 0; i < len(wfPools); i++ {
		simdID := (a.lastSIMDID + i) % len(wfPools)
		typeMask := make([]bool, 7)
		wfPool := wfPools[simdID]
		for _, wf := range wfPool.wfs {
			if wf.State != wavefront.WfReady || wf.InstToIssue == nil {
				continue
			}
			if a.shouldPrioritize(wf) && !typeMask[wf.InstToIssue.ExeUnit] {
				wfToIssue = append(wfToIssue, wf)
				typeMask[wf.InstToIssue.ExeUnit] = true
				// fmt.Println("Prioritizing wavefront", wf.UID, "on SIMD", simdID, "for GPU", a.ThisGPUID)
			}
		}
	}

	// Then, fill remaining slots with standard logic
	for i := 0; i < len(wfPools); i++ {
		simdID := (a.lastSIMDID + i) % len(wfPools)
		typeMask := make([]bool, 7)
		wfPool := wfPools[simdID]
		for _, wf := range wfPool.wfs {
			if wf.State != wavefront.WfReady || wf.InstToIssue == nil || a.wfExisted(wf, wfToIssue) {
				continue
			}

			if !typeMask[wf.InstToIssue.ExeUnit] {
				wfToIssue = append(wfToIssue, wf)
				typeMask[wf.InstToIssue.ExeUnit] = true
			}
		}
	}

	if len(wfToIssue) != 0 {
		a.lastSIMDID = (a.lastSIMDID + len(wfToIssue)) % len(wfPools)
	}

	return wfToIssue
}

func (a *IssueArbiter) wfExisted(wf *wavefront.Wavefront, wfToIssue []*wavefront.Wavefront) bool {
	for _, w := range wfToIssue {
		if w.UID == wf.UID {
			return true
		}
	}
	return false
}

func (a *IssueArbiter) moveToNextSIMD(wfPools []*WavefrontPool) {
	a.lastSIMDID++
	if a.lastSIMDID >= len(wfPools) {
		a.lastSIMDID = 0
	}
}

func (a *IssueArbiter) shouldPrioritize(
	wf *wavefront.Wavefront,
) bool {
	shouldPrioritize := false
	for i := 0; i < 64; i++ {
		wi := wf.WorkItems[i]
		processingID := (wi.WG.IDY*wi.WG.SizeY+wi.IDY)*64 + (wi.WG.IDX*wi.WG.SizeX + wi.IDX)
		if i%int(16) == 0 {
			shouldPrioritize = writeback.WfSignUp.CheckWanted(a.ThisGPUID, uint64(processingID)) || shouldPrioritize
		}
	}
	return shouldPrioritize
}

func (a *IssueArbiter) isAllWfPoolsEmpty(wfPools []*WavefrontPool) bool {
	for _, wfPool := range wfPools {
		if len(wfPool.wfs) != 0 {
			return false
		}
	}
	return true
}
