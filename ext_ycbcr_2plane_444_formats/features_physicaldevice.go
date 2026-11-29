package ext_ycbcr_2plane_444_formats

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

// PhysicalDeviceYcbcr2Plane444FormatsFeatures describes whether the implementation
// supports additional 2-plane 444 Y′CbCr formats
//
// https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceYcbcr2Plane444FormatsFeaturesEXT.html
type PhysicalDeviceYcbcr2Plane444FormatsFeatures struct {
	// Ycbcr2Plane444Formats indicates that the implementation supports querying format
	// features for, and using, all of the formats added by this extension
	Ycbcr2Plane444Formats bool

	common.NextOptions
	common.NextOutData
}

func (o PhysicalDeviceYcbcr2Plane444FormatsFeatures) PopulateCPointer(allocator *cgoparam.Allocator, preallocatedPointer unsafe.Pointer, next unsafe.Pointer) (unsafe.Pointer, error) {
	if preallocatedPointer == nil {
		preallocatedPointer = allocator.Malloc(int(unsafe.Sizeof([1]C.VkPhysicalDeviceYcbcr2Plane444FormatsFeaturesEXT{})))
	}

	features := (*C.VkPhysicalDeviceYcbcr2Plane444FormatsFeaturesEXT)(preallocatedPointer)
	features.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_YCBCR_2_PLANE_444_FORMATS_FEATURES_EXT
	features.pNext = next
	features.ycbcr2plane444Formats = C.VkBool32(0)

	if o.Ycbcr2Plane444Formats {
		features.ycbcr2plane444Formats = C.VkBool32(1)
	}

	return preallocatedPointer, nil
}

func (o *PhysicalDeviceYcbcr2Plane444FormatsFeatures) PopulateHeader(allocator *cgoparam.Allocator, preallocatedPointer unsafe.Pointer, next unsafe.Pointer) (unsafe.Pointer, error) {
	if preallocatedPointer == nil {
		preallocatedPointer = allocator.Malloc(int(unsafe.Sizeof([1]C.VkPhysicalDeviceYcbcr2Plane444FormatsFeaturesEXT{})))
	}

	features := (*C.VkPhysicalDeviceYcbcr2Plane444FormatsFeaturesEXT)(preallocatedPointer)
	features.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_YCBCR_2_PLANE_444_FORMATS_FEATURES_EXT
	features.pNext = next

	return preallocatedPointer, nil
}

func (o *PhysicalDeviceYcbcr2Plane444FormatsFeatures) PopulateOutData(cDataPointer unsafe.Pointer, helpers ...any) (next unsafe.Pointer, err error) {
	features := (*C.VkPhysicalDeviceYcbcr2Plane444FormatsFeaturesEXT)(cDataPointer)
	o.Ycbcr2Plane444Formats = features.ycbcr2plane444Formats != C.VkBool32(0)

	return features.pNext, nil
}
