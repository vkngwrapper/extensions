package ext_tooling_info

import (
	"github.com/vkngwrapper/core/v3/common"
	"github.com/vkngwrapper/core/v3/core1_0"
)

//go:generate go run go.uber.org/mock/mockgen -source extiface.go -destination ./mocks/extension.go -package mock_tooling_info

// ExtensionDriver contains all commands for the ext_tooling_info
//
// https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_tooling_info.html
type ExtensionDriver interface {
	GetPhysicalDeviceToolProperties(physicalDevice core1_0.PhysicalDevice, outDataFactory func() *PhysicalDeviceToolProperties) ([]*PhysicalDeviceToolProperties, common.VkResult, error)
}
