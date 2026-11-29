package ext_ycbcr_2plane_444_formats

/*
#include <stdlib.h>
#include "../vulkan/vulkan.h"
*/
import "C"
import "github.com/vkngwrapper/core/v3/core1_0"

const (
	// ExtensionName is "VK_EXT_ycbcr_2plane_444_formats"
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_ycbcr_2plane_444_formats.html
	ExtensionName string = C.VK_EXT_YCBCR_2PLANE_444_FORMATS_EXTENSION_NAME

	// FormatG10X6_B10X6R10x6_2PlaneFullHorizontalPacked specifies an unsigned normalized multi-planar format that has a 10-bit G component in the
	// top 10 bits of each 16-bit word of plane 0, and a two-component, 32-bit BR plane 1 consisting of a 10-bit B
	// component in the top 10 bits of the word in bytes 0..1, and a 10-bit R component in the top 10 bits of the word
	// bytes 2..3, with the bottom 6 bits of each word unused.  Both planes have the same dimensions and each R, G, and B
	// component contributes to a single texel.  The location of each plane when this image is in linear layout can
	// be determined by core1_0.CoreDeviceDriver.GetImageSubresourceLayout, using core1_1.ImageAspectPlane0 for the
	// G plane, and core1_1.ImageAspectPlane1 for the BR plane.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatG10X6_B10X6R10X6_2PlaneFullHorizontalPacked core1_0.Format = C.VK_FORMAT_G10X6_B10X6R10X6_2PLANE_444_UNORM_3PACK16_EXT

	// FormatG12X4_B12X4R12X4_2PlaneFullHorizontalPacked specifies an unsigned normalized multi-planar format that has a
	// 12-bit G component in the top 12 bits of each 16-bit word of plane 0, and a two-component, 32-bit BR plane 1
	// consisting of a 12-bit B component in the top 12 bits of the word in bytes 0..1, and a 12-bit R component in the top
	// 12 bits of the word in bytes 2..3, with the bottom 4 bits of each word unused. Both planes have the same dimensions
	// and each R, G, and B component contributes to a single texel. The location of each plane when this image is in linear
	// layout can be determined via core1_0.CoreDeviceDriver.GetImageSubresourceLayout, using core1_1.ImageAspectPlane0 for
	// the G plane, and core1_1.ImageAspectPlane1 for the BR plane.
	FormatG12X4_B12X4R12X4_2PlaneFullHorizontalPacked core1_0.Format = C.VK_FORMAT_G12X4_B12X4R12X4_2PLANE_444_UNORM_3PACK16_EXT

	// FormatG16_B16R16_2PlaneFullHorizontal specifies an unsigned normalized multi-planar format that has a 16-bit G
	// component in each 16-bit word of plane 0, and a two-component, 32-bit BR plane 1 consisting of a 16-bit B
	// component in the word in bytes 0..1, and a 16-bit R component in the word in bytes 2..3. Both planes have the
	// same dimensions and each R, G, and B component contributes to a single texel. The location of each plane when
	// this image is in linear layout can be determined via core1_0.CoreDeviceDriver.GetImageSubresourceLayout, using
	// core1_1.ImageAspectPlane0 for the G plane, and core1_1.ImageAspectPlane1 for the BR plane.
	FormatG16_B16R16_2PlaneFullHorizontal core1_0.Format = C.VK_FORMAT_G16_B16R16_2PLANE_444_UNORM_EXT

	// FormatG8_B8R8_2PlaneFullHorizontal specifies an unsigned normalized multi-planar format that has an 8-bit G
	// component in plane 0, and a two-component, 16-bit BR plane 1 consisting of an 8-bit B component in byte 0 and
	// an 8-bit R component in byte 1. Both planes have the same dimensions and each R, G, and B component contributes
	//  to a single texel. The location of each plane when this image is in linear layout can be determined via
	// core1_0.CoreDeviceDriver.GetImageSubresourceLayout, using core1_1.ImageAspectPlane0 for the G plane, and
	// core1_1.ImageAspectPlane1 for the BR plane.
	FormatG8_B8R8_2PlaneFullHorizontal core1_0.Format = C.VK_FORMAT_G8_B8R8_2PLANE_444_UNORM_EXT
)

func init() {
	FormatG10X6_B10X6R10X6_2PlaneFullHorizontalPacked.Register("2-Plane G10(X6) B10(X6)R10(X6) Full Horizontal Chroma (Component-Packed)")
	FormatG12X4_B12X4R12X4_2PlaneFullHorizontalPacked.Register("2-Plane G12(X4) B12(X4)R12(X4) Full Horizontal Chroma (Component-Packed)")
	FormatG16_B16R16_2PlaneFullHorizontal.Register("2-Plane G16 B16R16 Full Horizontal Chroma")
	FormatG8_B8R8_2PlaneFullHorizontal.Register("2-Plane G8 B8R8 Full Horizontal Chroma")
}
