package khr_maintenance4_loader

//go:generate go run go.uber.org/mock/mockgen -source loader.go -destination ../mocks/loader.go -package mock_maintenance4

/*
#include <stdlib.h>
#include "../../vulkan/vulkan.h"

#cgo noescape cgoGetDeviceBufferMemoryRequirmentsKHR
#cgo noescape cgoGetDeviceImageMemoryRequirementsKHR
#cgo noescape cgoGetDeviceImageSparseMemoryRequirementsKHR

void cgoGetDeviceBufferMemoryRequirmentsKHR(PFN_vkGetDeviceBufferMemoryRequirementsKHR fn, VkDevice device, VkDeviceBufferMemoryRequirementsKHR *pInfo, VkMemoryRequirements2 *pMemoryRequirements) {
	fn(device, pInfo, pMemoryRequirements);
}

void cgoGetDeviceImageMemoryRequirementsKHR(PFN_vkGetDeviceImageMemoryRequirementsKHR fn, VkDevice device, VkDeviceImageMemoryRequirementsKHR *pInfo, VkMemoryRequirements2 *pMemoryRequirements) {
	fn(device, pInfo, pMemoryRequirements);
}

void cgoGetDeviceImageSparseMemoryRequirementsKHR(PFN_vkGetDeviceImageSparseMemoryRequirementsKHR fn, VkDevice device, VkDeviceImageMemoryRequirementsKHR *pInfo, uint32_t *pSparseMemoryRequirementCount, VkSparseImageMemoryRequirements2 *pSparseMemoryRequirements) {
	fn(device, pInfo, pSparseMemoryRequirementCount, pSparseMemoryRequirements);
}

*/
import "C"
import (
	"unsafe"

	"github.com/CannibalVox/cgoparam"
	"github.com/vkngwrapper/core/v3/loader"
)

type Loader interface {
	VkGetDeviceBufferMemoryRequirementsKHR(device loader.VkDevice, pInfo *VkDeviceBufferMemoryRequirementsKHR, pMemoryRequirements *loader.VkMemoryRequirements2)
	VkGetDeviceImageMemoryRequirementsKHR(device loader.VkDevice, pInfo *VkDeviceImageMemoryRequirementsKHR, pMemoryRequirements *loader.VkMemoryRequirements2)
	VkGetDeviceImageSparseMemoryRequirementsKHR(device loader.VkDevice, pInfo *VkDeviceImageMemoryRequirementsKHR, pSparseMemoryRequirementCount *loader.Uint32, pSparseMemoryRequirements *loader.VkSparseImageMemoryRequirements2)
}

type VkDeviceImageMemoryRequirementsKHR C.VkDeviceImageMemoryRequirementsKHR
type VkDeviceBufferMemoryRequirementsKHR C.VkDeviceBufferMemoryRequirementsKHR
type VkPhysicalDeviceMaintenance4FeaturesKHR C.VkPhysicalDeviceMaintenance4FeaturesKHR
type VkPhysicalDeviceMaintenance4PropertiesKHR C.VkPhysicalDeviceMaintenance4PropertiesKHR

type CLoader struct {
	coreLoader                                loader.Loader
	getDeviceBufferMemoryRequirementsKHR      C.PFN_vkGetDeviceBufferMemoryRequirementsKHR
	getDeviceImageMemoryRequirementsKHR       C.PFN_vkGetDeviceImageMemoryRequirementsKHR
	getDeviceImageSparseMemoryRequirementsKHR C.PFN_vkGetDeviceImageSparseMemoryRequirementsKHR
}

func CreateLoaderFromCore(coreLoader loader.Loader) *CLoader {
	arena := cgoparam.GetAlloc()
	defer cgoparam.ReturnAlloc(arena)

	return &CLoader{
		coreLoader:                                coreLoader,
		getDeviceBufferMemoryRequirementsKHR:      (C.PFN_vkGetDeviceBufferMemoryRequirementsKHR)(coreLoader.LoadProcAddr((*loader.Char)(arena.CString("vkGetDeviceBufferMemoryRequirementsKHR")))),
		getDeviceImageMemoryRequirementsKHR:       (C.PFN_vkGetDeviceImageMemoryRequirementsKHR)(coreLoader.LoadProcAddr((*loader.Char)(arena.CString("vkGetDeviceImageMemoryRequirementsKHR")))),
		getDeviceImageSparseMemoryRequirementsKHR: (C.PFN_vkGetDeviceImageSparseMemoryRequirementsKHR)(coreLoader.LoadProcAddr((*loader.Char)(arena.CString("vkGetDeviceImageSparseMemoryRequirementsKHR")))),
	}
}

func (d *CLoader) VkGetDeviceBufferMemoryRequirementsKHR(device loader.VkDevice, pInfo *VkDeviceBufferMemoryRequirementsKHR, pMemoryRequirements *loader.VkMemoryRequirements2) {
	if d.getDeviceBufferMemoryRequirementsKHR == nil {
		panic("attempt to call extension method vkGetDeviceBufferMemoryRequirementsKHR when extension not present")
	}

	C.cgoGetDeviceBufferMemoryRequirmentsKHR(
		d.getDeviceBufferMemoryRequirementsKHR,
		(C.VkDevice)(unsafe.Pointer(device)),
		(*C.VkDeviceBufferMemoryRequirementsKHR)(pInfo),
		(*C.VkMemoryRequirements2)(unsafe.Pointer(pMemoryRequirements)),
	)
}

func (d *CLoader) VkGetDeviceImageMemoryRequirementsKHR(device loader.VkDevice, pInfo *VkDeviceImageMemoryRequirementsKHR, pMemoryRequirements *loader.VkMemoryRequirements2) {
	if d.getDeviceImageMemoryRequirementsKHR == nil {
		panic("attempt to call extension method vkGetDeviceImageMemoryRequirementsKHR when extension not present")
	}

	C.cgoGetDeviceImageMemoryRequirementsKHR(
		d.getDeviceImageMemoryRequirementsKHR,
		(C.VkDevice)(unsafe.Pointer(device)),
		(*C.VkDeviceImageMemoryRequirementsKHR)(pInfo),
		(*C.VkMemoryRequirements2)(unsafe.Pointer(pMemoryRequirements)),
	)
}

func (d *CLoader) VkGetDeviceImageSparseMemoryRequirementsKHR(device loader.VkDevice, pInfo *VkDeviceImageMemoryRequirementsKHR, pSparseMemoryRequirementCount *loader.Uint32, pSparseMemoryRequirements *loader.VkSparseImageMemoryRequirements2) {
	if d.getDeviceImageSparseMemoryRequirementsKHR == nil {
		panic("attempt to call extension method vkGetDeviceImageSparseMemoryRequirementsKHR when extension not present")
	}

	C.cgoGetDeviceImageSparseMemoryRequirementsKHR(
		d.getDeviceImageSparseMemoryRequirementsKHR,
		(C.VkDevice)(unsafe.Pointer(device)),
		(*C.VkDeviceImageMemoryRequirementsKHR)(pInfo),
		(*C.uint32_t)(pSparseMemoryRequirementCount),
		(*C.VkSparseImageMemoryRequirements2)(unsafe.Pointer(pSparseMemoryRequirements)),
	)
}

var _ Loader = &CLoader{}
