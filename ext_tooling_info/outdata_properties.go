package ext_tooling_info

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

type PhysicalDeviceToolProperties struct {
	Name        string
	Version     string
	Purposes    ToolPurposeFlags
	Description string
	Layer       string

	common.NextOutData
}

func (o *PhysicalDeviceToolProperties) PopulateHeader(allocator *cgoparam.Allocator, preallocatedPointer unsafe.Pointer, next unsafe.Pointer) (unsafe.Pointer, error) {
	if preallocatedPointer == nil {
		preallocatedPointer = allocator.Malloc(int(unsafe.Sizeof([1]C.VkPhysicalDeviceToolPropertiesEXT{})))
	}

	props := (*C.VkPhysicalDeviceToolPropertiesEXT)(preallocatedPointer)
	props.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_TOOL_PROPERTIES
	props.pNext = next

	return preallocatedPointer, nil
}

func (o *PhysicalDeviceToolProperties) PopulateOutData(cDataPointer unsafe.Pointer, helpers ...any) (next unsafe.Pointer, err error) {
	props := (*C.VkPhysicalDeviceToolPropertiesEXT)(cDataPointer)

	o.Name = C.GoString((*C.char)(&props.name[0]))
	o.Version = C.GoString((*C.char)(&props.version[0]))
	o.Purposes = ToolPurposeFlags(props.purposes)
	o.Description = C.GoString((*C.char)(&props.description[0]))
	o.Layer = C.GoString((*C.char)(&props.layer[0]))

	return props.pNext, nil
}
