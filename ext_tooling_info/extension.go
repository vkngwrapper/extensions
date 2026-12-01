package ext_tooling_info

/*
#include <stdlib.h>
#include "../vulkan/vulkan.h"
*/
import "C"
import (
	"fmt"
	"unsafe"

	"github.com/CannibalVox/cgoparam"
	"github.com/vkngwrapper/core/v3/common"
	"github.com/vkngwrapper/core/v3/core1_0"
	"github.com/vkngwrapper/core/v3/loader"
	ext_tooling_info_loader "github.com/vkngwrapper/extensions/v3/ext_tooling_info/loader"
)

type VulkanExtensionDriver struct {
	driver ext_tooling_info_loader.Loader
}

// CreateExtensionDriverFromCoreDriver produces an ExtensionDriver object from a Device with
// ext_extended_dynamic_state2 loaded
func CreateExtensionDriverFromCoreDriver(coreDriver core1_0.DeviceDriver) ExtensionDriver {
	device := coreDriver.Device()

	if !device.IsDeviceExtensionActive(ExtensionName) {
		return nil
	}

	return CreateExtensionDriverFromLoader(ext_tooling_info_loader.CreateLoaderFromCore(coreDriver.Loader()))
}

// CreateExtensionDriverFromLoader generates an ExtensionDriver from a loader.Loader object- this is usually
// used in tests to build an ExtensionDriver from mock drivers
func CreateExtensionDriverFromLoader(driver ext_tooling_info_loader.Loader) *VulkanExtensionDriver {
	return &VulkanExtensionDriver{
		driver: driver,
	}
}

func (v *VulkanExtensionDriver) GetPhysicalDeviceToolProperties(physicalDevice core1_0.PhysicalDevice, outDataFactory func() *PhysicalDeviceToolProperties) ([]*PhysicalDeviceToolProperties, common.VkResult, error) {
	if !physicalDevice.Initialized() {
		return nil, core1_0.VKErrorUnknown, fmt.Errorf("physicalDevice cannot be uninitialized")
	}
	arena := cgoparam.GetAlloc()
	defer cgoparam.ReturnAlloc(arena)

	outDataCountPtr := (*loader.Uint32)(arena.Malloc(int(unsafe.Sizeof(C.uint32_t(0)))))

	res, err := v.driver.VkGetPhysicalDeviceToolPropertiesEXT(physicalDevice.Handle(), outDataCountPtr, nil)
	if err != nil {
		return nil, res, err
	}

	outDataCount := int(*outDataCountPtr)
	if outDataCount == 0 {
		return nil, core1_0.VKSuccess, nil
	}

	out := common.InitSlice(outDataCount, outDataFactory)

	outData, err := common.AllocOutDataHeaderSlice[ext_tooling_info_loader.VkPhysicalDeviceToolPropertiesEXT](arena, out)
	if err != nil {
		return nil, core1_0.VKErrorUnknown, err
	}

	res, err = v.driver.VkGetPhysicalDeviceToolPropertiesEXT(physicalDevice.Handle(), outDataCountPtr, outData)
	if err != nil {
		return nil, res, err
	}

	err = common.PopulateOutDataSlice[ext_tooling_info_loader.VkPhysicalDeviceToolPropertiesEXT](out, unsafe.Pointer(outData))
	if err != nil {
		return out, core1_0.VKErrorUnknown, err
	}

	return out, core1_0.VKSuccess, err
}
