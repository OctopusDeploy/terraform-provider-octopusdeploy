package schemas

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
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
