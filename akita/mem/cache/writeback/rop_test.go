package writeback

import (
	"log"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sarchlab/akita/v4/mem/cache"
	"github.com/sarchlab/akita/v4/mem/idealmemcontroller"
	"github.com/sarchlab/akita/v4/mem/mem"
	"github.com/sarchlab/akita/v4/sim"
	"github.com/sarchlab/akita/v4/sim/directconnection"
)

func TestRop(t *testing.T) {
	log.SetOutput(GinkgoWriter)
	RegisterFailHandler(Fail)
	RunSpecs(t, "Rop Suite")
}

var _ = Describe("ROP Stage", func() {
	var (
		mockCtrl            *gomock.Controller
		engine              sim.Engine
		victimFinder        *cache.LRUVictimFinder
		directory           *cache.DirectoryImpl
		addressToPortMapper *mem.SinglePortMapper
		storage             *mem.Storage
		cacheModule         *Comp
		dram                *idealmemcontroller.Comp
		conn                *directconnection.Comp
		agentPort           *MockPort
		controlAgentPort    *MockPort
	)

	BeforeEach(func() {
		mockCtrl = gomock.NewController(GinkgoT())
		agentPort = NewMockPort(mockCtrl)
		agentPort.EXPECT().
			SetConnection(gomock.Any()).
			AnyTimes()
		agentPort.EXPECT().
			PeekOutgoing().
			Return(nil).
			AnyTimes()
		agentPort.EXPECT().
			AsRemote().
			Return(sim.RemotePort("AgentPort")).
			AnyTimes()

		controlAgentPort = NewMockPort(mockCtrl)
		controlAgentPort.EXPECT().
			SetConnection(gomock.Any()).
			AnyTimes()
		controlAgentPort.EXPECT().
			PeekOutgoing().
			Return(nil).
			AnyTimes()
		controlAgentPort.EXPECT().
			AsRemote().
			Return(sim.RemotePort("ControlAgentPort")).
			AnyTimes()

		engine = sim.NewSerialEngine()
		directory = cache.NewDirectory(1024, 4, 64, victimFinder)
		addressToPortMapper = &mem.SinglePortMapper{}
		storage = mem.NewStorage(1024 * 4 * 64)

		builder := MakeBuilder().
			WithEngine(engine).
			WithByteSize(1024 * 4 * 64).
			WithNumReqPerCycle(4).
			WithAddressToPortMapper(addressToPortMapper)
		cacheModule = builder.Build("Cache")
		cacheModule.directory = directory
		cacheModule.storage = storage
		cacheModule.ROP = NewROP(cacheModule, engine, 0)

		dram = idealmemcontroller.MakeBuilder().
			WithEngine(engine).
			WithNewStorage(4 * mem.GB).
			WithFreq(1 * sim.GHz).
			WithLatency(200).
			Build("DRAM")

		addressToPortMapper.Port = dram.GetPortByName("Top").AsRemote()

		conn = directconnection.MakeBuilder().
			WithEngine(engine).
			WithFreq(1 * sim.GHz).
			Build("Connection")
		conn.PlugIn(cacheModule.topPort)
		conn.PlugIn(cacheModule.bottomPort)
		conn.PlugIn(cacheModule.controlPort)
		conn.PlugIn(dram.GetPortByName("Top"))
		conn.PlugIn(agentPort)
		conn.PlugIn(controlAgentPort)
	})

	AfterEach(func() {
		mockCtrl.Finish()
	})

	It("should send data ready to top", func() {
		dram.Storage.Write(0x10000, []byte{
			1, 2, 3, 4, 5, 6, 7, 8,
			1, 2, 3, 4, 5, 6, 7, 8,
			1, 2, 3, 4, 5, 6, 7, 8,
			1, 2, 3, 4, 5, 6, 7, 8,
			1, 2, 3, 4, 5, 6, 7, 8,
			1, 2, 3, 4, 5, 6, 7, 8,
			1, 2, 3, 4, 5, 6, 7, 8,
			1, 2, 3, 4, 5, 6, 7, 8,
		})

		atomMsg := &RopTransaction{
			id:          sim.GetIDGenerator().Generate(),
			action:      AtomicAdd,
			inputAddr1:  0x10004,
			outputAddr1: 0x10004,
		}

		read := mem.ReadReqBuilder{}.
			WithSrc(agentPort.AsRemote()).
			WithDst(cacheModule.topPort.AsRemote()).
			WithAddress(0x10004).
			WithByteSize(4).
			Build()
		cacheModule.topPort.Deliver(read)
		cacheModule.ROP.commandBuffer = append(cacheModule.ROP.commandBuffer, atomMsg)

		agentPort.EXPECT().Deliver(gomock.Any()).Do(func(dr *mem.DataReadyRsp) {
			Expect(dr.Data).To(Equal([]byte{5, 6, 7, 8}))
			Expect(dr.RespondTo).To(Equal(read.ID))
		})

		engine.Run()

	})
})
