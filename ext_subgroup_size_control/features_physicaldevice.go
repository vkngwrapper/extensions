package ext_subgroup_size_control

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

// PhysicalDeviceSubgroupSizeControlFeatures describes the subgroup size control features that
// can be supported by an implementation
//
// https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupSizeControlFeatures.html
type PhysicalDeviceSubgroupSizeControlFeatures struct {
	// SubgroupSizeControl indicates whether the implementation supports controlling shader
	// subgroup sizes via the PipelineShaderStageCreateAllowVaryingSubgroupSize flag and
	// the PipelineShaderStageRequiredSubgroupSizeCreateInfo structure
	SubgroupSizeControl bool
	// ComputeFullSubgroups indicates whbether the implementation supports requiring full
	// subgroups in compute, mesh, or task shaders via the PipelineShaderStageCreateRequireFullSubgroups
	// flag.
	ComputeFullSubgroups bool

	common.NextOptions
	common.NextOutData
}

func (o PhysicalDeviceSubgroupSizeControlFeatures) PopulateCPointer(allocator *cgoparam.Allocator, preallocatedPointer unsafe.Pointer, next unsafe.Pointer) (unsafe.Pointer, error) {
	if preallocatedPointer == nil {
		preallocatedPointer = allocator.Malloc(int(unsafe.Sizeof([1]C.VkPhysicalDeviceSubgroupSizeControlFeaturesEXT{})))
	}

	features := (*C.VkPhysicalDeviceSubgroupSizeControlFeaturesEXT)(preallocatedPointer)
	features.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_SUBGROUP_SIZE_CONTROL_FEATURES
	features.pNext = next
	features.subgroupSizeControl = C.VkBool32(0)
	features.computeFullSubgroups = C.VkBool32(0)

	if o.SubgroupSizeControl {
		features.subgroupSizeControl = C.VkBool32(1)
	}
	if o.ComputeFullSubgroups {
		features.computeFullSubgroups = C.VkBool32(1)
	}

	return preallocatedPointer, nil
}

func (o *PhysicalDeviceSubgroupSizeControlFeatures) PopulateHeader(allocator *cgoparam.Allocator, preallocatedPointer unsafe.Pointer, next unsafe.Pointer) (unsafe.Pointer, error) {
	if preallocatedPointer == nil {
		preallocatedPointer = allocator.Malloc(int(unsafe.Sizeof([1]C.VkPhysicalDeviceSubgroupSizeControlFeaturesEXT{})))
	}

	features := (*C.VkPhysicalDeviceSubgroupSizeControlFeaturesEXT)(preallocatedPointer)
	features.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_SUBGROUP_SIZE_CONTROL_FEATURES
	features.pNext = next

	return preallocatedPointer, nil
}

func (o *PhysicalDeviceSubgroupSizeControlFeatures) PopulateOutData(cDataPointer unsafe.Pointer, helpers ...any) (next unsafe.Pointer, err error) {
	features := (*C.VkPhysicalDeviceSubgroupSizeControlFeaturesEXT)(cDataPointer)
	o.SubgroupSizeControl = features.subgroupSizeControl != C.VkBool32(0)
	o.ComputeFullSubgroups = features.computeFullSubgroups != C.VkBool32(0)

	return features.pNext, nil
}
