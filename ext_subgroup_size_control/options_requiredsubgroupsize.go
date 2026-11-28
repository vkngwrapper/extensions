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

// PipelineShaderStageRequiredSubgroupSizeCreateInfo specifies the required subgroup size
// of a newly-created pipeline shader stage
//
// https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageRequiredSubgroupSizeCreateInfo.html
type PipelineShaderStageRequiredSubgroupSizeCreateInfo struct {
	// RequiredSubgroupSize is an unsigned integer value specifying the required subgroup
	// size for the newly-created pipeline shader stage
	RequiredSubgroupSize int

	common.NextOptions
}

func (o PipelineShaderStageRequiredSubgroupSizeCreateInfo) PopulateCPointer(allocator *cgoparam.Allocator, preallocatedPointer unsafe.Pointer, next unsafe.Pointer) (unsafe.Pointer, error) {
	if preallocatedPointer == nil {
		preallocatedPointer = allocator.Malloc(int(unsafe.Sizeof([1]C.VkPipelineShaderStageRequiredSubgroupSizeCreateInfoEXT{})))
	}

	features := (*C.VkPipelineShaderStageRequiredSubgroupSizeCreateInfoEXT)(preallocatedPointer)
	features.sType = C.VK_STRUCTURE_TYPE_PIPELINE_SHADER_STAGE_REQUIRED_SUBGROUP_SIZE_CREATE_INFO
	features.pNext = next
	features.requiredSubgroupSize = C.VkPrivateDataSlotCreateFlags(o.RequiredSubgroupSize)

	return preallocatedPointer, nil
}
