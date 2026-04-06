package mccl

import (
	"fmt"

	"github.com/sarchlab/mgpusim/v4/amd/driver"
)

// func AllToAll(
// 	d *driver.Driver,
// 	comms []*Communicator,
// 	data []driver.Ptr,
// 	dataSize int,
// 	sizePerBuf int,
// ) []driver.Ptr {
// 	numGPU := len(comms)
// 	// Compute the number of elements in each segment.
// 	// It is assumed here that each GPU sends dataSize elements that are divided equally among the GPUs.
// 	segDataSize := dataSize / numGPU
// 	// Optionally, if dataSize is not exactly divisible by numGPU, one might use:
// 	// segDataSize := (dataSize + numGPU - 1) / numGPU

// 	totalElements := segDataSize * numGPU
// 	totalBytes := uint64(totalElements * 4)

// 	// Allocate a new result buffer on each GPU.
// 	results := make([]driver.Ptr, numGPU)
// 	for i := 0; i < numGPU; i++ {
// 		d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
// 		results[i] = d.AllocateMemory(comms[i].Ctx, totalBytes)
// 	}

// 	// Create command queues for all GPUs.
// 	cmdQs := createCommandQueuesWithGPUIds(d, comms)
// 	numThread := 1024
// 	// Compute the number of chunks for a segment.
// 	segBigSteps := (segDataSize-1)/sizePerBuf + 1

// 	// Stage 1: Copy each GPU's local self–segment.
// 	// For GPU i, copy from its send buffer (data[i]) the segment that is destined for GPU i.
// 	// In the send buffer, the segment for GPU i starts at offset: i*segDataSize.
// 	// In the result buffer, the same block will reside at offset: i*segDataSize.
// 	for i := 0; i < numGPU; i++ {
// 		for chunk := 0; chunk < segBigSteps; chunk++ {
// 			chunkOffset := chunk * sizePerBuf
// 			currChunkSize := min(sizePerBuf, segDataSize-chunkOffset)
// 			// Source: in GPU i's send data, the block for GPU i starts at offset i*segDataSize.
// 			src := data[i] + driver.Ptr(4*uint64(i*segDataSize+chunkOffset))
// 			// Destination: same block in the result buffer.
// 			dst := results[i] + driver.Ptr(4*uint64(i*segDataSize+chunkOffset))
// 			kernelArgs := &pushKernelArgs{
// 				Src:       src,
// 				Dst:       dst,
// 				Size:      uint32(currChunkSize),
// 				NumThread: uint32(numThread),
// 			}
// 			d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
// 			d.EnqueueLaunchKernel(
// 				cmdQs[i],
// 				coPush,
// 				[3]uint32{uint32(numThread), 1, 1},
// 				[3]uint16{64, 1, 1},
// 				kernelArgs,
// 			)
// 		}
// 	}
// 	// Drain all command queues so that stage 1 is complete.
// 	for i := 0; i < numGPU; i++ {
// 		d.DrainCommandQueue(cmdQs[i])
// 	}

// 	// Stage 2: Ring-based communication to exchange segments.
// 	// For (numGPU-1) steps, each GPU sends a segment from its result buffer to its right–neighbor.
// 	// At each step, for GPU i, the segment chosen is:
// 	//     blockIndex = (i - step + numGPU) % numGPU
// 	// which initially is its self–segment and then rotates the blocks from its left.
// 	for step := 0; step < numGPU-1; step++ {
// 		for i := 0; i < numGPU; i++ {
// 			blockIndex := (i - step + numGPU) % numGPU
// 			dstGPU := (i + 1) % numGPU
// 			for chunk := 0; chunk < segBigSteps; chunk++ {
// 				chunkOffset := chunk * sizePerBuf
// 				currChunkSize := min(sizePerBuf, segDataSize-chunkOffset)
// 				// The source pointer in GPU i's result buffer:
// 				// Offset for block blockIndex = blockIndex * segDataSize + chunkOffset.
// 				src := results[i] + driver.Ptr(4*uint64(blockIndex*segDataSize+chunkOffset))
// 				// Destination pointer in the neighbor GPU's result buffer (same block index).
// 				dst := results[dstGPU] + driver.Ptr(4*uint64(blockIndex*segDataSize+chunkOffset))
// 				kernelArgs := &pushKernelArgs{
// 					Src:       src,
// 					Dst:       dst,
// 					Size:      uint32(currChunkSize),
// 					NumThread: uint32(numThread),
// 				}
// 				d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
// 				d.EnqueueLaunchKernel(
// 					cmdQs[i],
// 					coPush,
// 					[3]uint32{uint32(numThread), 1, 1},
// 					[3]uint16{64, 1, 1},
// 					kernelArgs,
// 				)
// 			}
// 		}
// 		// Make sure each ring communication step has completed.
// 		for i := 0; i < numGPU; i++ {
// 			d.DrainCommandQueue(cmdQs[i])
// 		}
// 	}

// 	// At this point every GPU’s result buffer contains one segment from each GPU.
// 	// The layout in each result buffer is:
// 	//   [segment0 (from GPU0), segment1 (from GPU1), …, segment(numGPU-1) (from GPU(numGPU-1))]
// 	return results
// }

func AllToAll(
	d *driver.Driver,
	comms []*Communicator,
	data []driver.Ptr,
	dataSize int,
	sizePerBuf int,
) []driver.Ptr {
	numGPU := len(comms)
	if numGPU == 0 {
		panic("No GPUs available for AllToAll operation")
	}

	// --- 1. Calculate Sizes and Allocate Result Buffers ---

	// Calculate segment size (number of elements per segment).
	// Use ceiling division to handle cases where dataSize is not perfectly divisible by numGPU.
	segDataSize := (dataSize + numGPU - 1) / numGPU

	// The result buffer on each GPU needs to hold N segments of size segDataSize.
	totalElementsPerGPU := segDataSize * numGPU
	elementSizeInBytes := uint64(4) // Assuming 4 bytes/element (e.g., float32/int32)
	totalBytesPerGPU := uint64(totalElementsPerGPU) * elementSizeInBytes

	// Allocate result buffers
	results := make([]driver.Ptr, numGPU)
	for i := 0; i < numGPU; i++ {
		d.SelectGPU(comms[i].Ctx, comms[i].GPUID)
		results[i] = d.AllocateMemory(comms[i].Ctx, totalBytesPerGPU)
	}

	// --- 2. Prepare for Kernel Launches ---

	// Create command queues for all GPUs
	cmdQs := createCommandQueuesWithGPUIds(d, comms) // Assuming this helper exists

	// Kernel launch parameters (consistent with original code)
	numThread := 1024            //
	workgroupSize := uint16(64)  //
	groupDim := [3]uint16{workgroupSize, 1, 1}

	// Calculate chunking info for transferring one segment
	numChunksPerSegment := (segDataSize + sizePerBuf - 1) / sizePerBuf
	fmt.Println("numChunksPerSegment:", numChunksPerSegment)
	// --- 3. Perform Pairwise Exchanges ---
	// Each GPU 'i' sends its 'j'-th segment (d_ij) to GPU 'j'.
	// GPU 'j' receives this segment and places it in its 'i'-th slot in results[j].

	for i := 0; i < numGPU; i++ {
		d.SelectGPU(comms[i].Ctx, comms[i].GPUID)

		for j := 0; j < numGPU; j++ {

			srcSegmentIndex := j
			dstSegmentIndex := i

			// Calculate the base byte offset for these segments
			srcBaseOffsetBytes := uint64(srcSegmentIndex*segDataSize) * elementSizeInBytes
			dstBaseOffsetBytes := uint64(dstSegmentIndex*segDataSize) * elementSizeInBytes

			for chunk := 0; chunk < numChunksPerSegment; chunk++ {
				chunkElemOffset := chunk * sizePerBuf // Offset in elements within the segment

				elemsInChunk := min(sizePerBuf, segDataSize-chunkElemOffset)

				if elemsInChunk <= 0 {
					continue // Should not happen with correct numChunksPerSegment calculation
				}

				chunkByteOffset := uint64(chunkElemOffset) * elementSizeInBytes

				srcPtr := data[i] + driver.Ptr(srcBaseOffsetBytes+chunkByteOffset)
				dstPtr := results[j] + driver.Ptr(dstBaseOffsetBytes+chunkByteOffset) // Write to results[j]

				kernelArgs := &pushKernelArgs{
					Src:       srcPtr,
					Dst:       dstPtr,
					Size:      uint32(elemsInChunk), // Assuming kernel takes element count
					NumThread: uint32(numThread),    // Pass config if needed by kernel
				}

				d.EnqueueLaunchKernel(
					cmdQs[i],
					coPushNew,
					[3]uint32{uint32(elemsInChunk), 1, 1},
					groupDim,
					kernelArgs,
				)
			} // End chunk loop
		} // End destination GPU loop
	} // End source GPU loop

	// --- 4. Synchronization ---
	// Wait for all enqueued copy operations initiated by all GPUs to complete.
	for i := 0; i < numGPU; i++ {
		d.DrainCommandQueue(cmdQs[i])
	}

	// --- 5. Cleanup (Optional) ---
	// Destroy command queues if they are temporary? Depends on usage pattern.
	// for _, q := range cmdQs { d.DestroyCommandQueue(q) }

	return results
}
