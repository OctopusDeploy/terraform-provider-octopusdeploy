package schemas

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDropSdkKubernetesClusterDeploymentTargetBlock(t *testing.T) {
	assert.True(t, DropSdkKubernetesClusterDeploymentTargetBlock("endpoint", []any{map[string]any{"id": "x"}}))
	assert.True(t, DropSdkKubernetesClusterDeploymentTargetBlock("container", nil))
	assert.True(t, DropSdkKubernetesClusterDeploymentTargetBlock("container", []any{map[string]any{"dockerfile": "", "feed_id": "", "git_url": "", "image": ""}}),
		"the SDK filled in an empty container from the API")
	assert.False(t, DropSdkKubernetesClusterDeploymentTargetBlock("container", []any{map[string]any{"dockerfile": "", "feed_id": "Feeds-1", "git_url": "", "image": "image"}}))
	assert.False(t, DropSdkKubernetesClusterDeploymentTargetBlock("authentication", []any{map[string]any{"account_id": ""}}))
}
