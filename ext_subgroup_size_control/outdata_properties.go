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
	"github.com/vkngwrapper/core/v3/core1_0"
)

// PhysicalDeviceSubgroupSizeControlProperties describes the control subgroup size properties
// of an implementation
//
// https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupSizeControlProperties.html
type PhysicalDeviceSubgroupSizeControlProperties struct {
	// MinSubgroupSize is the minimum subgroup size supported by this device. MinSubgroupSize
	// is at least one if any of the physical device’s queues support core1_0.QueueGraphics or
	// core1_0.QueueCompute. MinSubgroupSize is a power-of-two. MinSubgroupSize is less than or
	// equal to MaxSubgroupSize.
	MinSubgroupSize int
	// MaxSubgroupSize is the maximum subgroup size supported by this device. MaxSubgroupSize
	// is at least one if any of the physical device’s queues support core1_0.QueueGraphics or
	// core1_0.QueueCompute. MaxSubgroupSize is a power-of-two. MaxSubgroupSize is greater than
	// or equal to MinSubgroupSize.
	MaxSubgroupSize int
	// MaxComputeWorkgroupSubgroups is the maximum number of subgroups supported by the
	// implementation within a workgroup.
	MaxComputeWorkgroupSubgroups int
	// RequiredSubgroupStages is a bitfield of what shader stages support having a required
	// subgroup size specified.
	RequiredSubgroupSizeStages core1_0.ShaderStageFlags

	common.NextOutData
}

func (o *PhysicalDeviceSubgroupSizeControlProperties) PopulateHeader(allocator *cgoparam.Allocator, preallocatedPointer unsafe.Pointer, next unsafe.Pointer) (unsafe.Pointer, error) {
	if preallocatedPointer == nil {
		preallocatedPointer = allocator.Malloc(int(unsafe.Sizeof([1]C.VkPhysicalDeviceSubgroupSizeControlPropertiesEXT{})))
	}

	props := (*C.VkPhysicalDeviceSubgroupSizeControlPropertiesEXT)(preallocatedPointer)
	props.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_SUBGROUP_SIZE_CONTROL_PROPERTIES
	props.pNext = next

	return preallocatedPointer, nil
}

func (o *PhysicalDeviceSubgroupSizeControlProperties) PopulateOutData(cDataPointer unsafe.Pointer, helpers ...any) (next unsafe.Pointer, err error) {
	props := (*C.VkPhysicalDeviceSubgroupSizeControlPropertiesEXT)(cDataPointer)
	o.MinSubgroupSize = int(props.minSubgroupSize)
	o.MaxSubgroupSize = int(props.maxSubgroupSize)
	o.MaxComputeWorkgroupSubgroups = int(props.maxComputeWorkgroupSubgroups)
	o.RequiredSubgroupSizeStages = core1_0.ShaderStageFlags(props.requiredSubgroupSizeStages)

	return props.pNext, nil
}
