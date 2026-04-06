package mccl

import (
	"fmt"

	"github.com/sarchlab/mgpusim/v4/amd/driver"
)

// AllReduceRing performs AllReduce average operation.
func AllReduceRing(
	d *driver.Driver,
	comms []*Communicator,
	data []driver.Ptr,
	dataSize int,
	bufs []driver.Ptr,
	sizePerBuf int,
) {
	numGPU := len(comms)
	cmdQs := createCommandQueuesWithGPUIds(d, comms)
	bigSteps := (dataSize-1)/sizePerBuf + 1
	numThread := 1024

	for j := 0; j < bigSteps; j++ {
		dataOffset := j * sizePerBuf
		currBufSize := min(sizePerBuf, dataSize-j*sizePerBuf)
		eachGPUDataSize := currBufSize / numGPU
		if eachGPUDataSize*numGPU < currBufSize {
			eachGPUDataSize++
		}

		// Step 1: Perform k-1 push and k-1 reduce.
		for step := 0; step < numGPU-1; step++ {
			allReducePushToBuffer( // basically data copy
				d, comms, cmdQs, data, bufs, step, numGPU, numThread,
				uint64(currBufSize),
				uint64(eachGPUDataSize),
				uint64(dataOffset),
			)
			for i := range numGPU {
				d.DrainCommandQueue(cmdQs[i])
			}

			allReduceReduce(
				d, comms, cmdQs, data, bufs, step, numGPU, numThread,
				uint64(currBufSize),
				uint64(eachGPUDataSize),
				uint64(dataOffset),
			)
			for i := 0; i < numGPU; i++ {
				d.DrainCommandQueue(cmdQs[i])
			}
		}

		//Step 2: k-1 steps push only. push to next gpu directly
		for step := 0; step < numGPU-1; step++ {
			allReducePushToGPU(
				d, comms, cmdQs, data, step, numGPU, numThread,
				uint64(currBufSize),
				uint64(eachGPUDataSize),
				uint64(dataOffset),
			)
			for i := 0; i < numGPU; i++ {
				d.DrainCommandQueue(cmdQs[i])
			}
		}
	}
}

func AllGatherInPlace(
	d *driver.Driver,
	comms []*Communicator,
	data []driver.Ptr,
	dataSize int,
	sizePerBuf int,
) {
	numGPU := len(comms)

	// Create command queues.
	cmdQs := createCommandQueuesWithGPUIds(d, comms)
	numThread := 1024
	bigSteps := (dataSize-1)/sizePerBuf + 1

	fmt.Println(bigSteps)

	// Stage 2: Ring-based communication.
	// Each GPU sends one block per step to its right neighbor.
	// In each step, GPU i sends the block identified by:
	//     blockIndex = (i - step + numGPU) % numGPU
	// which means for step 0 GPU i sends its own block (block i).
	// The receiving GPU (i+1)%numGPU writes the data into the corresponding block.
	for step := 0; step < numGPU-1; step++ {
		for i := 0; i < numGPU; i++ {
			blockIndex := (i - step + numGPU) % numGPU
			dstGPU := (i + 1) % numGPU
			for chunk := 0; chunk < bigSteps; chunk++ {
				chunkOffset := chunk * sizePerBuf
				currChunkSize := min(sizePerBuf, dataSize-chunkOffset)
				// Compute pointer offsets within the result buffers.
				src := data[i] + driver.Ptr(4*uint64(blockIndex*dataSize+chunkOffset))
				dst := data[dstGPU] + driver.Ptr(4*uint64(blockIndex*dataSize+chunkOffset))
				kernelArgs := &pushKernelArgs{
					Src:       src,
					Dst:       dst,
					Size:      uint32(currChunkSize),
					NumThread: uint32(numThread),
				}
				d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
				d.EnqueueLaunchKernel(
					cmdQs[i],
					coPushNew,
					[3]uint32{uint32(currChunkSize), 1, 1},
					[3]uint16{256, 1, 1},
					kernelArgs,
				)
			}
		}
		// Wait for all GPUs to finish the current ring step.
		for i := 0; i < numGPU; i++ {
			d.DrainCommandQueue(cmdQs[i])
		}
	}
}

// AllGatherInPlaceScatterSingleQueue does an in-place AllGather by
// having each GPU i scatter its block i to every other GPU, using
// a single command-queue per GPU.
func AllGatherInPlaceScatterSingleQueue(
	d *driver.Driver,
	comms []*Communicator,
	data []driver.Ptr,
	bufs []driver.Ptr,
	dataSize int,
	sizePerBuf int,
) {
	numGPU := len(comms)
	cmdQs := createCommandQueuesWithGPUIds(d, comms)
	bigSteps := (dataSize-1)/sizePerBuf + 1
	numThread := 1024

	for j := 0; j < bigSteps; j++ {
		dataOffset := j * sizePerBuf
		currBufSize := min(sizePerBuf, dataSize-j*sizePerBuf)
		eachGPUDataSize := currBufSize / numGPU
		if eachGPUDataSize*numGPU < currBufSize {
			eachGPUDataSize++
		}

		// Step 1: Perform k-1 push and k-1 reduce.
		for step := 0; step < numGPU-1; step++ {
			allReducePushToBuffer( // basically data copy
				d, comms, cmdQs, data, bufs, step, numGPU, numThread,
				uint64(currBufSize),
				uint64(eachGPUDataSize),
				uint64(dataOffset),
			)
			for i := range numGPU {
				d.DrainCommandQueue(cmdQs[i])
			}
		}

		//Step 2: k-1 steps push only. push to next gpu directly
		for step := 0; step < numGPU-1; step++ {
			allReducePushToGPU(
				d, comms, cmdQs, data, step, numGPU, numThread,
				uint64(currBufSize),
				uint64(eachGPUDataSize),
				uint64(dataOffset),
			)
			for i := 0; i < numGPU; i++ {
				d.DrainCommandQueue(cmdQs[i])
			}
		}
	}
}

func AllGather(
	d *driver.Driver,
	comms []*Communicator,
	data []driver.Ptr,
	dataSize int,
	sizePerBuf int,
) []driver.Ptr {
	numGPU := len(comms)
	totalElements := dataSize * numGPU
	totalBytes := uint64(totalElements * 4)

	// Allocate a separate result buffer for each GPU.
	results := make([]driver.Ptr, numGPU)
	for i := 0; i < numGPU; i++ {
		d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
		results[i] = d.AllocateMemory(comms[i].Ctx, totalBytes)
	}

	// Create command queues.
	cmdQs := createCommandQueuesWithGPUIds(d, comms)
	numThread := 1024
	bigSteps := (dataSize-1)/sizePerBuf + 1

	fmt.Println(bigSteps)

	// Stage 1: Local copy.
	// Each GPU i copies its local data from data[i] into block i (at offset i * dataSize)
	// within its result buffer.
	for chunk := 0; chunk < bigSteps; chunk++ {
		chunkOffset := chunk * sizePerBuf
		currChunkSize := min(sizePerBuf, dataSize-chunkOffset)
		for i := 0; i < numGPU; i++ {
			// Copy from the local data buffer.
			src := data[i] + driver.Ptr(4*uint64(chunkOffset))
			// Copy into the result buffer block reserved for GPU i.
			dstOffset := uint64(i*dataSize + chunkOffset)
			dst := results[i] + driver.Ptr(4*dstOffset)
			kernelArgs := &pushKernelArgs{
				Src:       src,
				Dst:       dst,
				Size:      uint32(currChunkSize),
				NumThread: uint32(numThread),
			}
			d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
			d.EnqueueLaunchKernel(
				cmdQs[i],
				coPushNew,
				[3]uint32{uint32(currChunkSize), 1, 1},
				[3]uint16{256, 1, 1},
				kernelArgs,
			)
		}
	}
	// Wait for all GPUs to finish the local copy.
	for i := 0; i < numGPU; i++ {
		d.DrainCommandQueue(cmdQs[i])
	}

	// Stage 2: Ring-based communication.
	// Each GPU sends one block per step to its right neighbor.
	// In each step, GPU i sends the block identified by:
	//     blockIndex = (i - step + numGPU) % numGPU
	// which means for step 0 GPU i sends its own block (block i).
	// The receiving GPU (i+1)%numGPU writes the data into the corresponding block.
	for step := 0; step < numGPU-1; step++ {
		for i := 0; i < numGPU; i++ {
			blockIndex := (i - step + numGPU) % numGPU
			dstGPU := (i + 1) % numGPU
			for chunk := 0; chunk < bigSteps; chunk++ {
				chunkOffset := chunk * sizePerBuf
				currChunkSize := min(sizePerBuf, dataSize-chunkOffset)
				// Compute pointer offsets within the result buffers.
				src := results[i] + driver.Ptr(4*uint64(blockIndex*dataSize+chunkOffset))
				dst := results[dstGPU] + driver.Ptr(4*uint64(blockIndex*dataSize+chunkOffset))
				kernelArgs := &pushKernelArgs{
					Src:       src,
					Dst:       dst,
					Size:      uint32(currChunkSize),
					NumThread: uint32(numThread),
				}
				d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
				d.EnqueueLaunchKernel(
					cmdQs[i],
					coPushNew,
					[3]uint32{uint32(currChunkSize), 1, 1},
					[3]uint16{256, 1, 1},
					kernelArgs,
				)
			}
		}
		// Wait for all GPUs to finish the current ring step.
		for i := 0; i < numGPU; i++ {
			d.DrainCommandQueue(cmdQs[i])
		}
	}

	// Now every GPU's result buffer contains the full gathered data:
	// The data is stored in order as [block0 (from GPU 0), block1 (from GPU 1), ..., block(numGPU-1)].
	return results
}

func ReduceScatter(
	d *driver.Driver,
	comms []*Communicator,
	data []driver.Ptr,
	dataSize int,
	bufs []driver.Ptr,
	sizePerBuf int,
) []driver.Ptr {
	// Number of GPUs (ranks)
	numGPU := len(comms)
	// Compute the block size that each GPU is to receive.
	// (blockSize = ceil(dataSize/numGPU))
	blockSize := dataSize / numGPU
	if blockSize*numGPU < dataSize {
		blockSize++
	}

	// Allocate a result buffer for each GPU.
	// Each result buffer will hold exactly the block of reduced data,
	// which has 'blockSize' elements (each element assumed to be 4 bytes).
	results := make([]driver.Ptr, numGPU)
	for i := 0; i < numGPU; i++ {
		d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
		results[i] = d.AllocateMemory(comms[i].Ctx, uint64(blockSize*4))
	}

	// Create command queues with GPU IDs.
	cmdQs := createCommandQueuesWithGPUIds(d, comms)
	numThread := 1024

	// We'll process the block in chunks if sizePerBuf is smaller than blockSize.
	bigSteps := (blockSize-1)/sizePerBuf + 1

	// Phase 1: Initialize each GPU's result buffer with its own input contribution.
	// The contribution for GPU i is the i-th block in its input,
	// located at offset = i * blockSize.
	for i := 0; i < numGPU; i++ {
		for j := 0; j < bigSteps; j++ {
			chunkOffset := j * sizePerBuf
			currChunkSize := min(sizePerBuf, blockSize-j*sizePerBuf)
			// For GPU i, the desired block is at offset = i * blockSize in its input data.
			src := data[i] + driver.Ptr(4*uint64(i*blockSize+chunkOffset))
			// Copy into the beginning of its result buffer.
			dst := results[i] + driver.Ptr(4*uint64(chunkOffset))
			kernelArgs := &pushKernelArgs{
				Src:       src,
				Dst:       dst,
				Size:      uint32(currChunkSize),
				NumThread: uint32(numThread),
			}
			d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
			d.EnqueueLaunchKernel(
				cmdQs[i],
				coPush,
				[3]uint32{uint32(numThread), 1, 1},
				[3]uint16{64, 1, 1},
				kernelArgs,
			)
		}
	}
	// Ensure that all GPUs finish their local copies.
	for i := 0; i < numGPU; i++ {
		d.DrainCommandQueue(cmdQs[i])
	}

	// Phase 2: Ring-based reduction.
	// Each GPU i will accumulate contributions for its designated block
	// from the other GPUs. In a ring algorithm, every GPU eventually provides
	// its contribution for block i. Since we already copied its own local contribution,
	// we need to run numGPU-1 reduction steps.
	//
	// For step s = 0 .. numGPU-2, each GPU i determines the source GPU index
	// from which to take the next contribution. We choose:
	//      srcRank = (i - s - 1 + numGPU) % numGPU
	// Then, for each chunk in the block, we launch a kernel that reads the chunk
	// from GPU srcRank’s input buffer (from offset = i * blockSize) and reduces it
	// into the result buffer on GPU i.
	for step := 0; step < numGPU-1; step++ {
		for i := 0; i < numGPU; i++ {
			srcRank := (i - step - 1 + numGPU) % numGPU
			for j := 0; j < bigSteps; j++ {
				chunkOffset := j * sizePerBuf
				currChunkSize := min(sizePerBuf, blockSize-j*sizePerBuf)
				// From GPU 'srcRank', the contribution for block i is located at offset = i * blockSize.
				src := data[srcRank] + driver.Ptr(4*uint64(i*blockSize+chunkOffset))
				// Reduce into the local result buffer of GPU i.
				dst := results[i] + driver.Ptr(4*uint64(chunkOffset))
				// Use a reduction kernel to perform: dst = dst ⊕ src (e.g. element-wise sum).
				// We use the same kernel structure as in allReduceReduce.
				// Here, 'Last' is set to 0 because we do not do a final alignment.
				kernelArgs := &allReduceReduceKernelArgs{
					Buf:       src,
					Store:     dst,
					Size:      uint32(currChunkSize),
					NumThread: uint32(numThread),
					GPUNum:    uint32(numGPU),
					Last:      0,
				}
				d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
				d.EnqueueLaunchKernel(
					cmdQs[i],
					coReduce,
					[3]uint32{uint32(numThread), 1, 1},
					[3]uint16{64, 1, 1},
					kernelArgs,
				)
			}
		}
		// Wait for all GPUs to complete the current ring step.
		for i := 0; i < numGPU; i++ {
			d.DrainCommandQueue(cmdQs[i])
		}
	}

	// At this point, each GPU i’s result buffer holds the reduced data (its designated block)
	// with all contributions from every GPU accumulated.
	// Note that we did not perform any further reordering or alignment.
	return results
}

func createCommandQueues(
	d *driver.Driver,
	comms []*Communicator,
) []*driver.CommandQueue {
	numGPU := len(comms)
	cmdQs := make([]*driver.CommandQueue, numGPU)

	for i := 0; i < numGPU; i++ {
		cmdQ := d.CreateCommandQueue(comms[i].Ctx)
		cmdQs[i] = cmdQ
	}

	return cmdQs
}

func createCommandQueuesWithGPUIds(
	d *driver.Driver,
	comms []*Communicator,
) []*driver.CommandQueue {
	numGPU := len(comms)
	cmdQs := make([]*driver.CommandQueue, numGPU)

	for i := 0; i < numGPU; i++ {
		d.SelectGPU(comms[i].Ctx, i+1)
		cmdQ := d.CreateCommandQueue(comms[i].Ctx)
		cmdQs[i] = cmdQ
	}

	return cmdQs
}

func createCommandQueuesWithMultiChannelGPUIds(
	d *driver.Driver,
	comms []*MultiChannelCommunicator,
	channelsPerGPU int,
) []*driver.CommandQueue {
	numGPU := len(comms)
	cmdQs := make([]*driver.CommandQueue, numGPU*channelsPerGPU)
	for i := 0; i < numGPU; i++ {
		for j := 0; j < channelsPerGPU; j++ {
			d.SelectGPU(comms[i].Ctx[j], i+1)
			cmdQ := d.CreateCommandQueue(comms[i].Ctx[j])
			cmdQs[i*channelsPerGPU+j] = cmdQ
		}
	}

	return cmdQs
}

func allReducePushToBuffer(
	d *driver.Driver,
	comms []*Communicator,
	cmdQs []*driver.CommandQueue,
	data, bufs []driver.Ptr,
	step, numGPU, numThread int,
	currBufSize, pushSize, offset uint64,
) {
	for i := 0; i < numGPU; i++ {
		chunkIndex := uint64((i + numGPU - step) % numGPU)
		src := data[i]
		src += driver.Ptr(4 * (offset + chunkIndex*pushSize))
		dst := bufs[(i+1)%numGPU]
		dst += driver.Ptr(4 * chunkIndex * pushSize)

		sizeToPush := minUint64(pushSize, currBufSize-chunkIndex*pushSize)
		if sizeToPush < 0 {
			sizeToPush = 0
		}

		d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
		kernelArgs := &pushKernelArgs{
			Src:       src,
			Dst:       dst,
			Size:      uint32(sizeToPush),
			NumThread: uint32(numThread),
		}
		d.EnqueueLaunchKernel(
			cmdQs[i],
			coPushNew,
			[3]uint32{uint32(sizeToPush), 1, 1},
			[3]uint16{64, 1, 1},
			kernelArgs,
		)
	}
}

func allReduceReduce(
	d *driver.Driver,
	comms []*Communicator,
	cmdQs []*driver.CommandQueue,
	data, bufs []driver.Ptr,
	step, numGPU, numThread int,
	currBufSize, pushSize, offset uint64,
) {
	for i := 0; i < numGPU; i++ {
		chunkIndex := uint64((i + numGPU - (step + 1)) % numGPU)

		store := data[i]
		store += driver.Ptr(4 * (offset + chunkIndex*pushSize))
		buf := bufs[i]
		buf += driver.Ptr(4 * (chunkIndex * pushSize))

		sizeToPush := minUint64(pushSize, currBufSize-chunkIndex*pushSize)
		if sizeToPush < 0 {
			sizeToPush = 0
		}

		var lastReduce uint32
		if step == numGPU-2 {
			//last reduce
			lastReduce = 1
		}

		d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
		kernelArgs := &allReduceReduceKernelArgs{
			Buf:       buf,
			Store:     store,
			Size:      uint32(sizeToPush),
			NumThread: uint32(numThread),
			GPUNum:    uint32(numGPU),
			Last:      lastReduce,
		}
		d.EnqueueLaunchKernel(
			cmdQs[i],
			coReduce,
			[3]uint32{uint32(numThread), 1, 1},
			[3]uint16{64, 1, 1},
			kernelArgs,
		)
	}
}

func allReducePushToGPU(
	d *driver.Driver,
	comms []*Communicator,
	cmdQs []*driver.CommandQueue,
	data []driver.Ptr,
	step, numGPU, numThread int,
	currBufSize, pushSize, offset uint64,
) {
	for i := 0; i < numGPU; i++ {
		chunkIndex := uint64((i + 1 + numGPU - step) % numGPU)

		src := data[i]
		src += driver.Ptr(4 * (offset + chunkIndex*pushSize))
		dst := data[(i+1)%numGPU]
		dst += driver.Ptr(4 * (offset + chunkIndex*pushSize))

		sizeToPush := minUint64(pushSize, currBufSize-chunkIndex*pushSize)
		if sizeToPush < 0 {
			sizeToPush = 0
		}

		d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
		kernelArgs := &pushKernelArgs{
			Src:       src,
			Dst:       dst,
			Size:      uint32(sizeToPush),
			NumThread: uint32(numThread),
		}
		d.EnqueueLaunchKernel(
			cmdQs[i],
			coPushNew,
			[3]uint32{uint32(sizeToPush), 1, 1},
			[3]uint16{64, 1, 1},
			kernelArgs,
		)
	}
}

func allGatherPushToGPU(
	d *driver.Driver,
	comms []*Communicator,
	cmdQs []*driver.CommandQueue,
	data []driver.Ptr,
	step, numGPU, numThread int,
	currBufSize, pushSize, offset uint64,
) {
	for i := 0; i < numGPU; i++ {
		chunkIndex := uint64((i + numGPU - step) % numGPU)

		src := data[i]
		src += driver.Ptr(4 * (offset + chunkIndex*pushSize))
		dst := data[(i+1)%numGPU]
		dst += driver.Ptr(4 * (offset + chunkIndex*pushSize))

		sizeToPush := minUint64(pushSize, currBufSize-chunkIndex*pushSize)
		if sizeToPush < 0 {
			sizeToPush = 0
		}

		d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
		kernelArgs := &pushKernelArgs{
			Src:       src,
			Dst:       dst,
			Size:      uint32(sizeToPush),
			NumThread: uint32(numThread),
		}
		d.EnqueueLaunchKernel(
			cmdQs[i],
			coPush,
			[3]uint32{uint32(numThread), 1, 1},
			[3]uint16{64, 1, 1},
			kernelArgs,
		)
	}
}
