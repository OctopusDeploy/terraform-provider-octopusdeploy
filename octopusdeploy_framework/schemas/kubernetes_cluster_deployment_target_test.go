package schemas

import (
	"context"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func kubernetesClusterContainerList(feedID string, image string) types.List {
	attributeTypes := getKubernetesClusterContainerAttributeTypes()
	return types.ListValueMust(types.ObjectType{AttrTypes: attributeTypes}, []attr.Value{types.ObjectValueMust(attributeTypes, map[string]attr.Value{
		"dockerfile": types.StringValue(""),
		"feed_id":    types.StringValue(feedID),
		"git_url":    types.StringValue(""),
		"image":      types.StringValue(image),
	})})
}

func TestKubernetesClusterDeploymentTargetModelDropSdkBlocks(t *testing.T) {
	endpointType := GetDeploymentTargetEndpointListType().ElemType

	empty := KubernetesClusterDeploymentTargetModel{
		Container: kubernetesClusterContainerList("", ""),
		Endpoint:  types.ListValueMust(endpointType, []attr.Value{}),
	}
	empty.DropSdkBlocks()
	assert.True(t, empty.Endpoint.IsNull())
	assert.True(t, empty.Container.IsNull(), "the SDK filled in an empty container from the API")

	configured := KubernetesClusterDeploymentTargetModel{Container: kubernetesClusterContainerList("Feeds-1", "image")}
	configured.DropSdkBlocks()
	assert.True(t, configured.Endpoint.IsNull())
	assert.Equal(t, kubernetesClusterContainerList("Feeds-1", "image"), configured.Container)
}

func TestIsSdkFilledEndpoint(t *testing.T) {
	sdkFilled, diags := FlattenDeploymentTargetEndpointElement(machines.NewCloudRegionEndpoint())
	require.False(t, diags.HasError())
	assert.True(t, IsSdkFilledEndpoint(sdkFilled), "the SDK wrote every endpoint value")

	attributeTypes := GetDeploymentTargetEndpointAttributeTypes()
	values := map[string]attr.Value{}
	for name, attributeType := range attributeTypes {
		value, err := attributeType.ValueFromTerraform(context.Background(), tftypes.NewValue(attributeType.TerraformType(context.Background()), nil))
		require.NoError(t, err)
		values[name] = value
	}
	values["communication_style"] = types.StringValue("None")
	configured := types.ListValueMust(types.ObjectType{AttrTypes: attributeTypes}, []attr.Value{types.ObjectValueMust(attributeTypes, values)})
	assert.False(t, IsSdkFilledEndpoint(configured), "a configured endpoint leaves values null")

	assert.False(t, IsSdkFilledEndpoint(types.ListNull(types.ObjectType{AttrTypes: attributeTypes})))
}

func TestOfflinePackageDropDeploymentTargetModelDropSdkBlocks(t *testing.T) {
	attributeTypes := GetOfflinePackageDropDestinationAttributeTypes()
	destination := func(destinationType string, dropFolderPath string) types.List {
		return types.ListValueMust(types.ObjectType{AttrTypes: attributeTypes}, []attr.Value{types.ObjectValueMust(attributeTypes, map[string]attr.Value{
			"destination_type": types.StringValue(destinationType),
			"drop_folder_path": types.StringValue(dropFolderPath),
		})})
	}

	serverDefault := OfflinePackageDropDeploymentTargetModel{Destination: destination(defaultOfflinePackageDropDestinationType, "")}
	serverDefault.DropSdkBlocks()
	assert.True(t, serverDefault.Endpoint.IsNull())
	assert.True(t, serverDefault.Destination.IsNull(), "the SDK filled in the server's default destination")

	configured := OfflinePackageDropDeploymentTargetModel{Destination: destination("FileSystem", `C:\Drop`)}
	configured.DropSdkBlocks()
	assert.Equal(t, destination("FileSystem", `C:\Drop`), configured.Destination)
}
