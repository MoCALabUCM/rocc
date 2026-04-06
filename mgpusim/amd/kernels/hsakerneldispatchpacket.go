package kernels

// An HsaKernelDispatchPacket is an AQL packet for launching a kernel on a
// GPU.
type HsaKernelDispatchPacket struct {
	Header             uint16
	Setup              uint16
	WorkgroupSizeX     uint16
	WorkgroupSizeY     uint16
	WorkgroupSizeZ     uint16
	reserverd0         uint16
	GridSizeX          uint32
	GridSizeY          uint32
	GridSizeZ          uint32
	PrivateSegmentSize uint32
	GroupSegmentSize   uint32
	KernelObject       uint64
	KernargAddress     uint64
	reserved2          uint64
	CompletionSignal   uint64

	// YUAN:
	TileSize      uint64
	ResPtr        uint64 // to store the collective resutls matrix addr, Virt
	DPtr          uint64 // to store the b.dd's addr, Virt,
	TotalElemSize uint64
	// the driver will convert the virt addr to phy addr.
	DataType uint16
	CollType uint16
}
