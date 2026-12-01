package ext_tooling_info_loader

/*
#include <stdlib.h>
#include "../../vulkan/vulkan.h"

#cgo noescape cgoGetPhysicalDeviceToolPropertiesEXT

VkResult cgoGetPhysicalDeviceToolPropertiesEXT(
	PFN_vkGetPhysicalDeviceToolProperties fn,
    VkPhysicalDevice                            physicalDevice,
    uint32_t*                                   pToolCount,
    VkPhysicalDeviceToolProperties*             pToolProperties) {

	return fn(physicalDevice, pToolCount, pToolProperties);
}

*/
import "C"
import (
	"unsafe"

	"github.com/CannibalVox/cgoparam"
	"github.com/vkngwrapper/core/v3/common"
	"github.com/vkngwrapper/core/v3/loader"
)

type VkPhysicalDeviceToolPropertiesEXT C.VkPhysicalDeviceToolPropertiesEXT
type VkToolPurposeFlags C.VkToolPurposeFlagsEXT

//go:generate go run go.uber.org/mock/mockgen -source loader.go -destination ../mocks/loader.go -package mock_tooling_info

type Loader interface {
	VkGetPhysicalDeviceToolPropertiesEXT(physicalDevice loader.VkPhysicalDevice, pToolCount *loader.Uint32, pToolProperties *VkPhysicalDeviceToolPropertiesEXT) (common.VkResult, error)
}

type CLoader struct {
	coreLoader loader.Loader

	getPhysicalDeviceToolProperties C.PFN_vkGetPhysicalDeviceToolPropertiesEXT
}

func CreateLoaderFromCore(coreLoader loader.Loader) *CLoader {
	arena := cgoparam.GetAlloc()
	defer cgoparam.ReturnAlloc(arena)

	return &CLoader{
		coreLoader: coreLoader,

		getPhysicalDeviceToolProperties: (C.PFN_vkGetPhysicalDeviceToolPropertiesEXT)(coreLoader.LoadProcAddr((*loader.Char)(arena.CString("vkGetPhysicalDeviceToolPropertiesEXT")))),
	}
}

var _ Loader = &CLoader{}

func (c *CLoader) VkGetPhysicalDeviceToolPropertiesEXT(physicalDevice loader.VkPhysicalDevice, pToolCount *loader.Uint32, pToolProperties *VkPhysicalDeviceToolPropertiesEXT) (common.VkResult, error) {
	if c.getPhysicalDeviceToolProperties == nil {
		panic("attempt to call extension method vkGetPhysicalDeviceToolPropertiesEXT when extension not present")
	}

	res := common.VkResult(C.cgoGetPhysicalDeviceToolPropertiesEXT(c.getPhysicalDeviceToolProperties, C.VkPhysicalDevice(unsafe.Pointer(physicalDevice)), (*C.uint32_t)(pToolCount), (*C.VkPhysicalDeviceToolPropertiesEXT)(pToolProperties)))
	return res, res.ToError()
}
