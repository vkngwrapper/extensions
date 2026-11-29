package ext_texture_compression_astc_hdr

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

type PhysicalDeviceTextureCompressionASTCHDRFeatures struct {
	TextureCompressionASTCHDR bool

	common.NextOutData
	common.NextOptions
}

func (o PhysicalDeviceTextureCompressionASTCHDRFeatures) PopulateCPointer(allocator *cgoparam.Allocator, preallocatedPointer unsafe.Pointer, next unsafe.Pointer) (unsafe.Pointer, error) {
	if preallocatedPointer == nil {
		preallocatedPointer = allocator.Malloc(int(unsafe.Sizeof([1]C.VkPhysicalDeviceTextureCompressionASTCHDRFeaturesEXT{})))
	}

	features := (*C.VkPhysicalDeviceTextureCompressionASTCHDRFeaturesEXT)(preallocatedPointer)
	features.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_TEXTURE_COMPRESSION_ASTC_HDR_FEATURES
	features.pNext = next
	features.textureCompressionASTC_HDR = C.VkBool32(0)

	if o.TextureCompressionASTCHDR {
		features.textureCompressionASTC_HDR = C.VkBool32(1)
	}

	return preallocatedPointer, nil
}

func (o *PhysicalDeviceTextureCompressionASTCHDRFeatures) PopulateHeader(allocator *cgoparam.Allocator, preallocatedPointer unsafe.Pointer, next unsafe.Pointer) (unsafe.Pointer, error) {
	if preallocatedPointer == nil {
		preallocatedPointer = allocator.Malloc(int(unsafe.Sizeof([1]C.VkPhysicalDeviceTextureCompressionASTCHDRFeaturesEXT{})))
	}

	features := (*C.VkPhysicalDeviceTextureCompressionASTCHDRFeaturesEXT)(preallocatedPointer)
	features.sType = C.VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_TEXTURE_COMPRESSION_ASTC_HDR_FEATURES
	features.pNext = next

	return preallocatedPointer, nil
}

func (o *PhysicalDeviceTextureCompressionASTCHDRFeatures) PopulateOutData(cDataPointer unsafe.Pointer, helpers ...any) (next unsafe.Pointer, err error) {
	features := (*C.VkPhysicalDeviceTextureCompressionASTCHDRFeaturesEXT)(cDataPointer)
	o.TextureCompressionASTCHDR = features.textureCompressionASTC_HDR != C.VkBool32(0)

	return features.pNext, nil
}
