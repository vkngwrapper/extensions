package ext_tooling_info

/*
#include <stdlib.h>
#include "../vulkan/vulkan.h"
*/
import "C"
import "github.com/vkngwrapper/core/v3/common"

// ToolPurposeFlags specifies the purpose of an active tool
type ToolPurposeFlags int32

var toolPurposeFlagsMapping = common.NewFlagStringMapping[ToolPurposeFlags]()

func (f ToolPurposeFlags) Register(str string) {
	toolPurposeFlagsMapping.Register(f, str)
}
func (f ToolPurposeFlags) String() string {
	return toolPurposeFlagsMapping.FlagsToString(f)
}

const (
	// ExtensionName is "VK_EXT_tooling_info"
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_tooling_info.html
	ExtensionName string = C.VK_EXT_TOOLING_INFO_EXTENSION_NAME

	// ToolPurposeAdditionalFeatures specifies that the tool provides additional API
	// features/extensions on top of the underlying implementation.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBits.html
	ToolPurposeAdditionalFeatures ToolPurposeFlags = C.VK_TOOL_PURPOSE_ADDITIONAL_FEATURES_BIT_EXT

	// ToolPurposeModifyingFeatures specifies that the tool modifies the API
	// features/limits/extensions presented to the application.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBits.html
	ToolPurposeModifyingFeatures ToolPurposeFlags = C.VK_TOOL_PURPOSE_MODIFYING_FEATURES_BIT_EXT

	// ToolPurposeProfiling specifies that the tool provides profiling of API usage.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBits.html
	ToolPurposeProfiling ToolPurposeFlags = C.VK_TOOL_PURPOSE_PROFILING_BIT_EXT

	// ToolPurposeTracing specifies that the tool is capturing data about the application’s
	// API usage, including anything from simple logging to capturing data for later replay.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBits.html
	ToolPurposeTracing ToolPurposeFlags = C.VK_TOOL_PURPOSE_TRACING_BIT_EXT

	// ToolPurposeValidation specifies that the tool provides validation of API usage.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBits.html
	ToolPurposeValidation ToolPurposeFlags = C.VK_TOOL_PURPOSE_VALIDATION_BIT_EXT

	// ToolPurposeDebugMarkers specifies that the tool consumes debug markers or object
	// debug annotation, queue labels, or command buffer labels
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBits.html
	ToolPurposeDebugMarkers ToolPurposeFlags = C.VK_TOOL_PURPOSE_DEBUG_MARKERS_BIT_EXT

	// ToolPurposeDebugReporting specifies that the tool reports additional information
	// to the application via callbacks specified by ext_debug_utils.ExtensionDriver.CreateDebugUtilsMessenger
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBits.html
	ToolPurposeDebugReporting ToolPurposeFlags = C.VK_TOOL_PURPOSE_DEBUG_REPORTING_BIT_EXT
)

func init() {
	ToolPurposeAdditionalFeatures.Register("AdditionalFeatures")
	ToolPurposeModifyingFeatures.Register("ModifyingFeatures")
	ToolPurposeProfiling.Register("Profiling")
	ToolPurposeTracing.Register("Tracing")
	ToolPurposeValidation.Register("Validation")
	ToolPurposeDebugMarkers.Register("DebugMarkers")
	ToolPurposeDebugReporting.Register("DebugReporting")
}
