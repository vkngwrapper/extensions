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

type PhysicalDeviceTexelBufferAlignmentFeatures struct {
	TexelBufferAlignment bool

	common.NextOutData
	common.NextOptions
}

func (o PhysicalDeviceTexelBufferAlignmentFeatures) PopulateCPointer(allocator *cgoparam.Allocator, preallocatedPointer unsafe.Pointer, next unsafe.Pointer) (unsafe.Pointer, error) {
	if preallocatedPointer == nil {
		preallocatedPointer = allocator.Malloc(int(unsafe.Sizeof([1]C.VkPhysicalDeviceTexelBufferAlignmentFeaturesEXT{})))
	}

	features := (*C.VkPhysicalDeviceTexelBufferAlignmentFeaturesEXT)(preallocatedPointer)
	features.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_TEXEL_BUFFER_ALIGNMENT_FEATURES_EXT
	features.pNext = next
	features.texelBufferAlignment = C.VkBool32(0)

	if o.TexelBufferAlignment {
		features.texelBufferAlignment = C.VkBool32(1)
	}

	return preallocatedPointer, nil
}

func (o *PhysicalDeviceTexelBufferAlignmentFeatures) PopulateHeader(allocator *cgoparam.Allocator, preallocatedPointer unsafe.Pointer, next unsafe.Pointer) (unsafe.Pointer, error) {
	if preallocatedPointer == nil {
		preallocatedPointer = allocator.Malloc(int(unsafe.Sizeof([1]C.VkPhysicalDeviceSubgroupSizeControlFeaturesEXT{})))
	}

	features := (*C.VkPhysicalDeviceTexelBufferAlignmentFeaturesEXT)(preallocatedPointer)
	features.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_TEXEL_BUFFER_ALIGNMENT_FEATURES_EXT
	features.pNext = next

	return preallocatedPointer, nil
}

func (o *PhysicalDeviceTexelBufferAlignmentFeatures) PopulateOutData(cDataPointer unsafe.Pointer, helpers ...any) (next unsafe.Pointer, err error) {
	features := (*C.VkPhysicalDeviceTexelBufferAlignmentFeaturesEXT)(cDataPointer)
	o.TexelBufferAlignment = features.texelBufferAlignment != C.VkBool32(0)

	return features.pNext, nil
}
