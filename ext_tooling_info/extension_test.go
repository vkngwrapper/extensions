package ext_tooling_info_test

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"github.com/vkngwrapper/core/v3/common"
	"github.com/vkngwrapper/core/v3/core1_0"
	"github.com/vkngwrapper/core/v3/loader"
	"github.com/vkngwrapper/core/v3/mocks"
	"github.com/vkngwrapper/extensions/v3/ext_tooling_info"
	ext_tooling_info_loader "github.com/vkngwrapper/extensions/v3/ext_tooling_info/loader"
	mock_tooling_info "github.com/vkngwrapper/extensions/v3/ext_tooling_info/mocks"
	"go.uber.org/mock/gomock"
)

func TestGetPhysicalToolProperties(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	instance := mocks.NewDummyInstance(common.Vulkan1_0, []string{})
	physicalDevice := mocks.NewDummyPhysicalDevice(instance, common.Vulkan1_0)

	extDriver := mock_tooling_info.NewMockLoader(ctrl)
	extension := ext_tooling_info.CreateExtensionDriverFromLoader(extDriver)

	extDriver.EXPECT().VkGetPhysicalDeviceToolPropertiesEXT(physicalDevice.Handle(), gomock.Not(gomock.Nil()), gomock.Nil()).
		DoAndReturn(func(physicalDevice loader.VkPhysicalDevice, pToolCount *loader.Uint32, pToolProperties *ext_tooling_info_loader.VkPhysicalDeviceToolPropertiesEXT) (common.VkResult, error) {
			*pToolCount = loader.Uint32(2)
			return core1_0.VKSuccess, nil
		})

	extDriver.EXPECT().VkGetPhysicalDeviceToolPropertiesEXT(physicalDevice.Handle(), gomock.Not(gomock.Nil()), gomock.Not(gomock.Nil())).
		DoAndReturn(func(physicalDevice loader.VkPhysicalDevice, pToolCount *loader.Uint32, pToolProperties *ext_tooling_info_loader.VkPhysicalDeviceToolPropertiesEXT) (common.VkResult, error) {
			require.Equal(t, *pToolCount, loader.Uint32(2))

			props := reflect.ValueOf(unsafe.Slice(pToolProperties, 2))
			prop := props.Index(0)
			writeString(prop.FieldByName("name"), 256, "Tool1")
			writeString(prop.FieldByName("version"), 256, "v1.0.0")
			writeString(prop.FieldByName("description"), 256, "A tool is cool")
			writeString(prop.FieldByName("layer"), 256, "LAYER1")
			*(*uint32)(unsafe.Pointer(prop.FieldByName("purposes").UnsafeAddr())) = 0x28

			prop = props.Index(1)
			writeString(prop.FieldByName("name"), 256, "SecondTool")
			writeString(prop.FieldByName("version"), 256, "v9.9.9")
			writeString(prop.FieldByName("description"), 256, "!!!!Tool!!!!")
			writeString(prop.FieldByName("layer"), 256, "LAYER2")
			*(*uint32)(unsafe.Pointer(prop.FieldByName("purposes").UnsafeAddr())) = 0x3

			return core1_0.VKSuccess, nil
		})

	properties, res, err := extension.GetPhysicalDeviceToolProperties(physicalDevice, nil)
	require.NoError(t, err)
	require.Equal(t, core1_0.VKSuccess, res)
	require.Equal(t, []*ext_tooling_info.PhysicalDeviceToolProperties{
		{
			Name:        "Tool1",
			Version:     "v1.0.0",
			Purposes:    ext_tooling_info.ToolPurposeAdditionalFeatures | ext_tooling_info.ToolPurposeDebugReporting,
			Description: "A tool is cool",
			Layer:       "LAYER1",
		},
		{
			Name:        "SecondTool",
			Version:     "v9.9.9",
			Purposes:    ext_tooling_info.ToolPurposeProfiling | ext_tooling_info.ToolPurposeValidation,
			Description: "!!!!Tool!!!!",
			Layer:       "LAYER2",
		},
	}, properties)
}

func writeString(field reflect.Value, maxLen int, strVal string) {
	strPtr := (*loader.Char)(unsafe.Pointer(field.UnsafeAddr()))
	strSlice := ([]loader.Char)(unsafe.Slice(strPtr, maxLen))
	for i, r := range []byte(strVal) {
		strSlice[i] = loader.Char(r)
	}
	strSlice[len(strVal)] = 0
}
