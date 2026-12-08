package octopusdeploy_framework

import (
	"testing"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func slotElement(name, slug types.String) schemas.PlatformHubProjectTemplateProcessElementModel {
	return schemas.PlatformHubProjectTemplateProcessElementModel{Slot: &schemas.PlatformHubProjectTemplateSlotModel{
		Name: name, Slug: slug, Description: types.StringValue(""),
	}}
}

func TestPlatformHubProcessElementsWithKnownSlotSlugs(t *testing.T) {
	prior := []schemas.PlatformHubProjectTemplateProcessElementModel{slotElement(types.StringValue("Build"), types.StringValue("build"))}

	t.Run("an unchanged slot keeps its slug", func(t *testing.T) {
		planned := []schemas.PlatformHubProjectTemplateProcessElementModel{slotElement(types.StringValue("Build"), types.StringUnknown())}
		got := platformHubProcessElementsWithKnownSlotSlugs(planned, prior)
		if got[0].Slot.Slug.ValueString() != "build" {
			t.Fatalf("slug = %s, want build", got[0].Slot.Slug)
		}
		if !planned[0].Slot.Slug.IsUnknown() {
			t.Fatal("the planned elements were changed")
		}
	})

	t.Run("a renamed slot stays unknown", func(t *testing.T) {
		planned := []schemas.PlatformHubProjectTemplateProcessElementModel{slotElement(types.StringValue("Test"), types.StringUnknown())}
		if got := platformHubProcessElementsWithKnownSlotSlugs(planned, prior); !got[0].Slot.Slug.IsUnknown() {
			t.Fatalf("slug = %s, want unknown", got[0].Slot.Slug)
		}
	})

	t.Run("a new slot stays unknown", func(t *testing.T) {
		planned := append(append([]schemas.PlatformHubProjectTemplateProcessElementModel{}, prior...), slotElement(types.StringValue("Deploy"), types.StringUnknown()))
		if got := platformHubProcessElementsWithKnownSlotSlugs(planned, prior); !got[1].Slot.Slug.IsUnknown() {
			t.Fatalf("slug = %s, want unknown", got[1].Slot.Slug)
		}
	})
}
