package ext_subgroup_size_control

/*
#include <stdlib.h>
#include "../vulkan/vulkan.h"
*/
import "C"
import "github.com/vkngwrapper/core/v3/core1_0"

const (
	// ExtensionName is "VK_EXT_subgroup_size_control"
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_subgroup_size_control.html
	ExtensionName string = C.VK_EXT_SUBGROUP_SIZE_CONTROL_EXTENSION_NAME

	// PipelineShaderStageCreateAllowVaryingSubgroupSize specifies that SubgroupSize may
	// vary in the shader stage
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateFlagBits.html
	PipelineShaderStageCreateAllowVaryingSubgroupSize core1_0.PipelineShaderStageCreateFlags = C.VK_PIPELINE_SHADER_STAGE_CREATE_ALLOW_VARYING_SUBGROUP_SIZE_BIT_EXT

	// PipelineShaderStageCreateRequireFullSubgroups specifies that the subgroup sizes must
	// be launched with all invocations active in the task, mesh, or compute stage.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateFlagBits.html
	PipelineShaderStageCreateRequireFullSubgroups core1_0.PipelineShaderStageCreateFlags = C.VK_PIPELINE_SHADER_STAGE_CREATE_REQUIRE_FULL_SUBGROUPS_BIT_EXT
)

func init() {
	PipelineShaderStageCreateAllowVaryingSubgroupSize.Register("AllowVaryingSubgroupSize")
	PipelineShaderStageCreateRequireFullSubgroups.Register("RequireFullSubgroups")
}
