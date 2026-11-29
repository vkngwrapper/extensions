package ext_texture_compression_astc_hdr

/*
#include <stdlib.h>
#include "../vulkan/vulkan.h"
*/
import "C"
import (
	"github.com/vkngwrapper/core/v3/core1_0"
	_ "github.com/vkngwrapper/extensions/v3/vulkan"
)

const (
	// ExtensionName is "VK_EXT_texture_compression_astc_hdr"
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_texture_compression_astc_hdr.html
	ExtensionName string = C.VK_EXT_TEXTURE_COMPRESSION_ASTC_HDR_EXTENSION_NAME

	// FormatASTC10x10_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 10x10 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC10x10_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_10x10_SFLOAT_BLOCK_EXT

	// FormatASTC10x5_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 10x5 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC10x5_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_10x5_SFLOAT_BLOCK_EXT

	// FormatASTC10x6_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 10x6 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC10x6_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_10x6_SFLOAT_BLOCK_EXT

	// FormatASTC10x8_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 10x8 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC10x8_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_10x8_SFLOAT_BLOCK_EXT

	// FormatASTC12x10_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 12x10 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC12x10_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_12x10_SFLOAT_BLOCK_EXT

	// FormatASTC12x12_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 12x12 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC12x12_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_12x12_SFLOAT_BLOCK_EXT

	// FormatASTC4x4_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 4x4 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC4x4_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_4x4_SFLOAT_BLOCK_EXT

	// FormatASTC5x4_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 5x4 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC5x4_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_5x4_SFLOAT_BLOCK_EXT

	// FormatASTC5x5_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 5x5 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC5x5_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_5x5_SFLOAT_BLOCK_EXT

	// FormatASTC6x5_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 6x5 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC6x5_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_6x5_SFLOAT_BLOCK_EXT

	// FormatASTC6x6_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 6x6 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC6x6_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_6x6_SFLOAT_BLOCK_EXT

	// FormatASTC8x5_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 8x5 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC8x5_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_8x5_SFLOAT_BLOCK_EXT

	// FormatASTC8x6_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 8x6 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC8x6_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_8x6_SFLOAT_BLOCK_EXT

	// FormatASTC8x8_SignedFloat specifies a four-component, ASTC comrpessed format where
	// each 128-bit compressed texel block encodes a 8x8 rectangle of signed floating-point
	// RGBA texel data.
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html
	FormatASTC8x8_SignedFloat core1_0.Format = C.VK_FORMAT_ASTC_8x8_SFLOAT_BLOCK_EXT
)

func init() {
	FormatASTC10x10_SignedFloat.Register("ASTC-Compressed (10x10) Signed Float")
	FormatASTC10x5_SignedFloat.Register("ASTC-Compressed (10x5) Signed Float")
	FormatASTC10x6_SignedFloat.Register("ASTC-Compressed (10x6) Signed Float")
	FormatASTC10x8_SignedFloat.Register("ASTC-Compressed (10x8) Signed Float")
	FormatASTC12x10_SignedFloat.Register("ASTC-Compressed (12x10) Signed Float")
	FormatASTC12x12_SignedFloat.Register("ASTC-Compressed (12x12) Signed Float")
	FormatASTC4x4_SignedFloat.Register("ASTC-Compressed (4x4) Signed Float")
	FormatASTC5x4_SignedFloat.Register("ASTC-Compressed (5x4) Signed Float")
	FormatASTC5x5_SignedFloat.Register("ASTC-Compressed (5x5) Signed Float")
	FormatASTC6x5_SignedFloat.Register("ASTC-Compressed (6x5) Signed Float")
	FormatASTC6x6_SignedFloat.Register("ASTC-Compressed (6x6) Signed Float")
	FormatASTC8x5_SignedFloat.Register("ASTC-Compressed (8x5) Signed Float")
	FormatASTC8x6_SignedFloat.Register("ASTC-Compressed (8x6) Signed Float")
	FormatASTC8x8_SignedFloat.Register("ASTC-Compressed (8x8) Signed Float")
}
