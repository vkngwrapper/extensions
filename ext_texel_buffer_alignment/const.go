package ext_texel_buffer_alignment

/*
#include <stdlib.h>
#include "../vulkan/vulkan.h"
*/
import "C"

const (
	// ExtensionName is "VK_EXT_texel_buffer_alignment"
	//
	// https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_texel_buffer_alignment.html
	ExtensionName string = C.VK_EXT_TEXEL_BUFFER_ALIGNMENT_EXTENSION_NAME
)
