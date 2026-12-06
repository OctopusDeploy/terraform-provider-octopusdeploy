package octopusdeploy_framework

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestGitTriggerSourcesSendEmptyFilePathListsAsEmptyArrays(t *testing.T) {
	emptyList, _ := types.ListValue(types.StringType, []attr.Value{})
	source, _ := types.ObjectValue(sourcesObjectType(), map[string]attr.Value{
		"deployment_action_slug": types.StringValue("deploy"),
		"git_dependency_name":    types.StringValue(""),
		"include_file_paths":     emptyList,
		"exclude_file_paths":     emptyList,
	})
	sources, _ := types.ListValue(types.ObjectType{AttrTypes: sourcesObjectType()}, []attr.Value{source})

	body, err := json.Marshal(convertListToGitTriggerSources(sources))

	require.NoError(t, err)
	require.JSONEq(t, `[{"DeploymentActionSlug":"deploy","GitDependencyName":"","IncludeFilePaths":[],"ExcludeFilePaths":[]}]`, string(body))
}
