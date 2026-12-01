package octopusdeploy_framework

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/tagsets"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestTagUpdatePreservesID(t *testing.T) {
	const (
		spaceID    = "Spaces-1"
		tagSetID   = "TagSets-1"
		tagID      = tagSetID + "/Tags-1"
		oldColor   = "#6e6e6e"
		newColor   = "#ff0000"
		tagSetPath = "/api/" + spaceID + "/tagsets/" + tagSetID
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodGet && (req.URL.Path == "/api" || req.URL.Path == "/api/" || req.URL.Path == "/api/"+spaceID):
			fmt.Fprint(w, `{"Links":{}}`)
		case req.Method == http.MethodGet && req.URL.Path == tagSetPath:
			fmt.Fprintf(w, `{"Id":%q,"SpaceId":%q,"Tags":[{"Id":%q,"Name":"Production","Color":%q}]}`, tagSetID, spaceID, tagID, oldColor)
		case req.Method == http.MethodPut && req.URL.Path == tagSetPath:
			var updatedTagSet tagsets.TagSet
			if err := json.NewDecoder(req.Body).Decode(&updatedTagSet); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if len(updatedTagSet.Tags) != 1 {
				t.Errorf("PUT contains %d tags, want 1", len(updatedTagSet.Tags))
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			tag := updatedTagSet.Tags[0]
			if tag.ID != tagID || tag.Color != newColor {
				t.Errorf("PUT tag has ID %q and color %q, want ID %q and color %q", tag.ID, tag.Color, tagID, newColor)
				w.WriteHeader(http.StatusForbidden)
				fmt.Fprint(w, `{"ErrorMessage":"Unexpected tag update"}`)
				return
			}
			json.NewEncoder(w).Encode(updatedTagSet)
		default:
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()

	ctx := context.Background()
	config := &Config{Address: server.URL, ApiKey: "API-ABCDEFGHIJKLMNOPQRSTUVWXYZ"}
	octopusClient, err := getClientForSpace(config, ctx, spaceID)
	require.NoError(t, err)
	config.Client = octopusClient
	tagResource := &tagTypeResource{Config: config}

	schema := schemas.TagSchema{}.GetResourceSchema()
	req := frameworkresource.UpdateRequest{
		State: tfsdk.State{Schema: schema},
		Plan:  tfsdk.Plan{Schema: schema},
	}
	state := schemas.TagResourceModel{
		ResourceModel: schemas.ResourceModel{ID: types.StringValue(tagID)},
		Name:          types.StringValue("Production"),
		Color:         types.StringValue(oldColor),
		TagSetId:      types.StringValue(tagSetID),
		TagSetSpaceId: types.StringValue(spaceID),
	}
	diags := req.State.Set(ctx, state)
	require.False(t, diags.HasError(), "%v", diags)

	plan := state
	plan.ID = types.StringUnknown()
	plan.Color = types.StringValue(newColor)
	diags = req.Plan.Set(ctx, plan)
	require.False(t, diags.HasError(), "%v", diags)

	resp := frameworkresource.UpdateResponse{State: req.State}
	tagResource.Update(ctx, req, &resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)

	var updated schemas.TagResourceModel
	diags = resp.State.Get(ctx, &updated)
	require.False(t, diags.HasError(), "%v", diags)
	assert.Equal(t, tagID, updated.ID.ValueString())
	assert.Equal(t, newColor, updated.Color.ValueString())
}

func TestAccTag(t *testing.T) {
	tagSetName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	tagSetMigrationName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	tagName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	tenantName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	tagColor := "#6e6e6e"
	tagResourceName := "octopusdeploy_tag." + tagName

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy:             testAccTagDestroy,
		Steps: []resource.TestStep{
			{
				Config: testTagConfig(tagSetName, tagName, tagColor),
				Check: resource.ComposeTestCheckFunc(
					testTagExists(tagResourceName),
					resource.TestCheckResourceAttr(tagResourceName, "name", tagName),
					resource.TestCheckResourceAttr(tagResourceName, "color", tagColor),
					resource.TestCheckResourceAttrSet(tagResourceName, "id"),
					resource.TestCheckResourceAttrSet(tagResourceName, "tag_set_id"),
					resource.TestCheckResourceAttrSet(tagResourceName, "tag_set_space_id"),
				),
			},
			{
				Config: testTagConfigUpdate(tagSetName, tagName, "#ff0000"),
				Check: resource.ComposeTestCheckFunc(
					testTagExists(tagResourceName),
					resource.TestCheckResourceAttr(tagResourceName, "name", tagName),
					resource.TestCheckResourceAttr(tagResourceName, "color", "#ff0000"),
					resource.TestCheckResourceAttrSet(tagResourceName, "id"),
					resource.TestCheckResourceAttrSet(tagResourceName, "tag_set_id"),
					resource.TestCheckResourceAttrSet(tagResourceName, "tag_set_space_id"),
				),
			},
			{
				Config: testTagMigrationConfigUpdate(tenantName, tagSetName, tagSetMigrationName, tagName, "#ff0000"),
				Check: resource.ComposeTestCheckFunc(
					testTagMigrationWorksAsExpected(t, tagResourceName, tagSetMigrationName),
				),
			},
			{
				ResourceName:      tagResourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccTagImportStateIdFunc(tagResourceName),
			},
		},
	})
}

func testTagMigrationWorksAsExpected(t *testing.T, n string, tagSetMigrationName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("no ID is set")
		}

		tagSetID := rs.Primary.Attributes["tag_set_id"]
		tagSet, err := tagsets.GetByID(octoClient, rs.Primary.Attributes["tag_set_space_id"], tagSetID)
		assert.Equal(t, tagSet.Name, tagSetMigrationName)

		if err != nil {
			return fmt.Errorf("error retrieving tag set: %s", err)
		}

		for _, tag := range tagSet.Tags {
			if tag.ID == rs.Primary.ID {
				return nil
			}
		}

		return fmt.Errorf("tag not found in tag set")
	}
}

func testTagConfig(tagSetName, tagName, tagColor string) string {
	var tfConfig = fmt.Sprintf(`
		resource "octopusdeploy_tag_set" "%s" {
			name        = "%s"
			description = "Test tag set"
		}

		resource "octopusdeploy_tag" "%s" {
			name        = "%s"
			color       = "%s"
			description = "Test tag"
			tag_set_id  = octopusdeploy_tag_set.%s.id
		}
	`, tagSetName, tagSetName, tagName, tagName, tagColor, tagSetName)
	return tfConfig
}

func testTagConfigUpdate(tagSetName, tagName, tagColor string) string {
	var tfConfig = fmt.Sprintf(`
		resource "octopusdeploy_tag_set" "%s" {
			name        = "%s"
			description = "Test tag set"
		}

		resource "octopusdeploy_tag" "%s" {
			name        = "%s"
			color       = "%s"
			description = "Updated test tag"
			tag_set_id  = octopusdeploy_tag_set.%s.id
		}
	`, tagSetName, tagSetName, tagName, tagName, tagColor, tagSetName)
	return tfConfig
}

func testTagMigrationConfigUpdate(tenantName, tagSetName, tagSetMigrationName, tagName, tagColor string) string {
	var tfConfig = fmt.Sprintf(`
		resource "octopusdeploy_tenant" "tenant1" {
			name        = "%s"
		}

		resource "octopusdeploy_tag_set" "%s" {
			name        = "%s"
			description = "Test tag set"
  			depends_on = [ octopusdeploy_tenant.tenant1 ]
		}

		resource "octopusdeploy_tag_set" "%s" {
			name        = "%s"
			description = "Test tag set"
			depends_on = [ octopusdeploy_tenant.tenant1 ]
		}

		resource "octopusdeploy_tag" "%s" {
			name        = "%s"
			color       = "%s"
			description = "Updated test tag"
			tag_set_id  = octopusdeploy_tag_set.%s.id
			depends_on = [ octopusdeploy_tenant.tenant1 ]
		}
	`, tenantName, tagSetName, tagSetName, tagSetMigrationName, tagSetMigrationName, tagName, tagName, tagColor, tagSetMigrationName)
	return tfConfig
}

func testAccTagDestroy(s *terraform.State) error {

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_tag" {
			continue
		}

		tagSetID := rs.Primary.Attributes["tag_set_id"]
		tagSet, err := tagsets.GetByID(octoClient, rs.Primary.Attributes["space_id"], tagSetID)
		if err != nil {
			return nil // If the tag set is gone, the tag is gone too
		}

		for _, tag := range tagSet.Tags {
			if tag.ID == rs.Primary.ID {
				return fmt.Errorf("Tag still exists")
			}
		}
	}

	return nil
}

func testAccTagImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("Not found: %s", resourceName)
		}

		tagID := rs.Primary.ID

		return tagID, nil
	}
}
