package octopusdeploy_framework

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Resources without a deleted outside Terraform case:
//   - space default retention policies, platform hub version control settings and built-in rate limiting policies
//     are settings that always exist and cannot be deleted.
//   - polling_subscription_id and tentacle_certificate only exist in Terraform state.
//   - built_in_trigger is covered by clearing automatic release creation; the server will not delete a project
//     that uses it.
//   - tag is covered in resource_tag_deleted_test.go; the deployment freezes, git_trigger, kubernetes_monitor and
//     project_auto_create_release in deleted_outside_terraform_remaining_test.go.

// deletedOutsideTerraformSteps returns the steps that check an object deleted outside Terraform (in the UI or API):
// apply config, run deleteFn, expect the next plan to create address again without an error, then apply again.
// The empty plan Terraform checks after the last apply confirms the object exists again.
func deletedOutsideTerraformSteps(t *testing.T, config string, address string, deleteFn func(*terraform.State) error) []resource.TestStep {
	var applied *terraform.State
	return []resource.TestStep{
		{
			Config: config,
			Check: func(s *terraform.State) error {
				applied = s
				return nil
			},
		},
		{
			PreConfig: func() {
				if err := deleteFn(applied); err != nil {
					t.Fatalf("deleting outside Terraform: %s", err)
				}
			},
			Config: config,
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreate),
				},
			},
			Check: func(s *terraform.State) error {
				_, err := stateAttributes(s, address)
				return err
			},
		},
	}
}

// testDeletedOutsideTerraform runs deletedOutsideTerraformSteps.
func testDeletedOutsideTerraform(t *testing.T, config string, address string, deleteFn func(*terraform.State) error) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps:                    deletedOutsideTerraformSteps(t, config, address, deleteFn),
	})
}

// deleteFromSpace deletes the object at address with DELETE /api/{spaceID}/{collection}/{id}.
func deleteFromSpace(spaceID string, address string, collection string) func(*terraform.State) error {
	return func(s *terraform.State) error {
		attributes, err := stateAttributes(s, address)
		if err != nil {
			return err
		}
		return deleteAPIPath(fmt.Sprintf("/api/%s/%s/%s", spaceID, collection, attributes["id"]))
	}
}

// deleteGlobal deletes the object at address with DELETE /api/{collection}/{id}.
func deleteGlobal(address string, collection string) func(*terraform.State) error {
	return func(s *terraform.State) error {
		attributes, err := stateAttributes(s, address)
		if err != nil {
			return err
		}
		return deleteAPIPath(fmt.Sprintf("/api/%s/%s", collection, attributes["id"]))
	}
}

func stateAttributes(s *terraform.State, address string) (map[string]string, error) {
	if s == nil {
		return nil, fmt.Errorf("no state from the first apply")
	}
	rs, ok := s.RootModule().Resources[address]
	if !ok {
		return nil, fmt.Errorf("%s not found in state", address)
	}
	return rs.Primary.Attributes, nil
}

// deleteAPIPath sends DELETE to the Octopus API.
func deleteAPIPath(path string) error {
	return sendAPIJSON(http.MethodDelete, path, nil, nil)
}

// updateAPIJSON reads the JSON object at path, changes it and writes it back with PUT.
func updateAPIJSON(path string, change func(map[string]any)) error {
	var body map[string]any
	if err := sendAPIJSON(http.MethodGet, path, nil, &body); err != nil {
		return err
	}
	change(body)
	return sendAPIJSON(http.MethodPut, path, body, nil)
}

// sendAPIJSON calls the Octopus API. It reads OCTOPUS_URL on each call so it goes through useOctopusAPIStub when a
// test uses it.
func sendAPIJSON(method string, path string, in any, out any) error {
	var requestBody io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return err
		}
		requestBody = strings.NewReader(string(raw))
	}

	request, err := http.NewRequest(method, strings.TrimRight(os.Getenv("OCTOPUS_URL"), "/")+path, requestBody)
	if err != nil {
		return err
	}
	request.Header.Set("X-Octopus-ApiKey", os.Getenv("OCTOPUS_APIKEY"))
	request.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	raw, _ := io.ReadAll(response.Body)
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("%s %s returned %d: %s", method, path, response.StatusCode, raw)
	}
	if out != nil {
		return json.Unmarshal(raw, out)
	}
	return nil
}
