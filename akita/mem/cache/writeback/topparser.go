package writeback

import (
	"github.com/sarchlab/akita/v4/mem/mem"
	"github.com/sarchlab/akita/v4/sim"
	"github.com/sarchlab/akita/v4/tracing"
)

type topParser struct {
	cache *Comp
}

func (p *topParser) Tick() bool {
	madeProgress := false
	madeProgress = p.TickTopPort() || madeProgress
	madeProgress = p.TickRopPort() || madeProgress
	return madeProgress
}

func (p *topParser) TickTopPort() bool {
	if p.cache.state != cacheStateRunning {
		return false
	}

	req := p.cache.topPort.PeekIncoming()
	if req == nil {
		return false
	}

	if !p.cache.dirStageBuffer.CanPush() {
		return false
	}

	trans := &transaction{
		id: sim.GetIDGenerator().Generate(),
	}

	// if strings.Contains(string(req.Meta().Src), "ROP") {
	// 	trans.atomic = true
	// }

	switch req := req.(type) {
	case *mem.ReadReq:
		trans.read = req
	case *mem.WriteReq:
		trans.write = req
	}

	p.cache.dirStageBuffer.Push(trans)

	p.cache.inFlightTransactions = append(p.cache.inFlightTransactions, trans)

	tracing.TraceReqReceive(req, p.cache)

	p.cache.topPort.RetrieveIncoming()

	return true
}

func (p *topParser) TickRopPort() bool {
	if p.cache.state != cacheStateRunning {
		return false
	}

	req := p.cache.ropPort.PeekIncoming()
	if req == nil {
		return false
	}

	trans := &transaction{
		id: sim.GetIDGenerator().Generate(),
	}

	switch req := req.(type) {
	case *mem.ReadReq:
		trans.read = req
	case *mem.WriteReq:
		trans.write = req
	}
	trans.atomic = true
	p.cache.dirStageBuffer.Push(trans)

	p.cache.inFlightTransactions = append(p.cache.inFlightTransactions, trans)

	tracing.TraceReqReceive(req, p.cache)

	p.cache.ropPort.RetrieveIncoming()

	return true
}
