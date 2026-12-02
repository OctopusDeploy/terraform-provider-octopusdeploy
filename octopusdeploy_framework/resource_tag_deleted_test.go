package octopusdeploy_framework

import (
	"fmt"
	"regexp"
	"slices"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/tagsets"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func tagDeletedTestConfig(spaceID, name string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_tag_set" "set" {
  name = "%[1]s"
}

resource "octopusdeploy_tag" "tag" {
  name       = "tag"
  color      = "#333333"
  tag_set_id = octopusdeploy_tag_set.set.id
}`, name)
}

// testTagDeletedOutsideTerraform applies the config, runs remove against the tag's tag set, and expects the next plan
// to create the tag again, then the apply to succeed.
func testTagDeletedOutsideTerraform(t *testing.T, remove func(tagSet *tagsets.TagSet, tagID string) error) {
	space := NewTestSpace(t)
	config := tagDeletedTestConfig(space.ID, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: func(s *terraform.State) error {
					rs := s.RootModule().Resources["octopusdeploy_tag.tag"]
					tagSet, err := tagsets.GetByID(octoClient, space.ID, rs.Primary.Attributes["tag_set_id"])
					if err != nil {
						return err
					}
					return remove(tagSet, rs.Primary.ID)
				},
				ExpectNonEmptyPlan: true,
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("octopusdeploy_tag.tag", plancheck.ResourceActionCreate),
					},
				},
				Check: resource.TestCheckResourceAttr("octopusdeploy_tag.tag", "name", "tag"),
			},
		},
	})
}

func TestAccTagSetDeletedOutsideTerraform(t *testing.T) {
	testTagDeletedOutsideTerraform(t, func(tagSet *tagsets.TagSet, _ string) error {
		return tagsets.DeleteByID(octoClient, tagSet.SpaceID, tagSet.GetID())
	})
}

func TestAccTagDeletedOutsideTerraform(t *testing.T) {
	testTagDeletedOutsideTerraform(t, func(tagSet *tagsets.TagSet, tagID string) error {
		tagSet.Tags = slices.DeleteFunc(tagSet.Tags, func(tag *tagsets.Tag) bool { return tag.ID == tagID })
		_, err := tagsets.Update(octoClient, tagSet)
		return err
	})
}

func TestAccTagDuplicateName(t *testing.T) {
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: tagDeletedTestConfig(space.ID, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)) + `
resource "octopusdeploy_tag" "duplicate" {
  name       = "tag"
  color      = "#333333"
  tag_set_id = octopusdeploy_tag_set.set.id
  depends_on = [octopusdeploy_tag.tag]
}`,
				ExpectError: regexp.MustCompile(`the tag name 'tag' is already in use`),
			},
		},
	})
}
