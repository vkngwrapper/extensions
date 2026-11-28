package ext_texel_buffer_alignment

/*
#include <stdlib.h>
#include "../vulkan/vulkan.h"
*/
import "C"
import (
	"unsafe"

	"github.com/CannibalVox/cgoparam"
	"github.com/vkngwrapper/core/v3/common"
)

type PhysicalDeviceTexelBufferAlignmentProperties struct {
	StorageTexelBufferOffsetAlignmentBytes       int
	StorageTexelBufferOffsetSingleTexelAlignment bool
	UniformTexelBufferOffsetAlignmentBytes       int
	UniformTexelBufferOffsetSingleTexelAlignment bool

	common.NextOutData
}

func (o *PhysicalDeviceTexelBufferAlignmentProperties) PopulateHeader(allocator *cgoparam.Allocator, preallocatedPointer unsafe.Pointer, next unsafe.Pointer) (unsafe.Pointer, error) {
	if preallocatedPointer == nil {
		preallocatedPointer = allocator.Malloc(int(unsafe.Sizeof([1]C.VkPhysicalDeviceTexelBufferAlignmentPropertiesEXT{})))
	}

	props := (*C.VkPhysicalDeviceTexelBufferAlignmentPropertiesEXT)(preallocatedPointer)
	props.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_TEXEL_BUFFER_ALIGNMENT_PROPERTIES
	props.pNext = next

	return preallocatedPointer, nil
}

func (o *PhysicalDeviceTexelBufferAlignmentProperties) PopulateOutData(cDataPointer unsafe.Pointer, helpers ...any) (next unsafe.Pointer, err error) {
	props := (*C.VkPhysicalDeviceTexelBufferAlignmentPropertiesEXT)(cDataPointer)
	o.StorageTexelBufferOffsetAlignmentBytes = int(props.storageTexelBufferOffsetAlignmentBytes)
	o.StorageTexelBufferOffsetSingleTexelAlignment = props.storageTexelBufferOffsetSingleTexelAlignment != C.VkBool32(0)
	o.UniformTexelBufferOffsetAlignmentBytes = int(props.uniformTexelBufferOffsetAlignmentBytes)
	o.UniformTexelBufferOffsetSingleTexelAlignment = props.uniformTexelBufferOffsetSingleTexelAlignment != C.VkBool32(0)

	return props.pNext, nil
}
