package main

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestSnakeCase(t *testing.T) {
	for in, want := range map[string]string{
		"Name":                           "name",
		"UseGuidedFailure":               "use_guided_failure",
		"AWSAccountId":                   "aws_account_id",
		"FeedUri":                        "feed_uri",
		"OIDCAuthentication":             "oidc_authentication",
		"ServiceManagementEndpointBase1": "service_management_endpoint_base1",
	} {
		if got := snakeCase(in); got != want {
			t.Errorf("snakeCase(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAttributeCandidates(t *testing.T) {
	if got, want := attributeCandidates("EnvironmentIds"), []string{"environment_ids", "environments"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := attributeCandidates("Name"), []string{"name"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

const testSwagger = `{
  "info": {"version": "2099.1"},
  "paths": {
    "/{spaceId}/widgets": {"post": {"parameters": [{"in": "body", "schema": {"$ref": "#/definitions/CreateWidgetCommand"}}]}},
    "/{spaceId}/gadgets": {"post": {"parameters": [{"in": "body", "schema": {"$ref": "#/definitions/CreateGadgetCommand"}}]}},
    "/{spaceId}/tasks": {"post": {"parameters": [{"in": "body", "schema": {"$ref": "#/definitions/CreateServerTaskCommand"}}]}},
    "/{spaceId}/feeds/{id}": {"get": {"responses": {"200": {"schema": {"$ref": "#/definitions/FeedResource"}}}}}
  },
  "definitions": {
    "CreateWidgetCommand": {"required": ["Name"], "properties": {
      "Id": {"type": "string"},
      "Name": {"type": "string"},
      "EnvironmentIds": {"type": "array", "items": {"type": "string"}},
      "Colour": {"type": "string", "description": "The widget's colour.", "enum": ["Red", "Blue"]},
      "Shape": {"type": "string"},
      "Internal": {"type": "string"},
      "Computed": {"type": "string", "readOnly": true}
    }},
    "CreateGadgetCommand": {"properties": {"Name": {"type": "string"}}},
    "CreateServerTaskCommand": {"properties": {"Name": {"type": "string"}}},
    "FeedResource": {"properties": {"FeedType": {"type": "string", "enum": ["NuGet", "Docker", "None"]}}}
  }
}`

func testConfig() *config {
	return &config{
		Resources: []ignoredResource{
			{API: "CreateServerTaskCommand", Reason: "runtime"},
			{API: "FeedResource.FeedType=None", Reason: "placeholder"},
			{API: "CreateGoneCommand", Reason: "stale"},
		},
		Properties: []ignoredProperty{{Resource: "octopusdeploy_widget", Property: "Internal", Reason: "internal"}},
		Aliases:    []alias{{Resource: "*", Property: "Shape", Attribute: "form"}},
	}
}

func TestCompare(t *testing.T) {
	a, err := parseSwagger([]byte(testSwagger))
	if err != nil {
		t.Fatal(err)
	}
	resources := map[string]*providerResource{
		"octopusdeploy_widget":     {Type: "octopusdeploy_widget", Attributes: map[string]bool{"name": true, "environments": true, "form": true}, ResourceFile: "resource_widget.go"},
		"octopusdeploy_nuget_feed": {Type: "octopusdeploy_nuget_feed", Attributes: map[string]bool{"name": true}},
		"octopusdeploy_unmapped":   {Type: "octopusdeploy_unmapped", Attributes: map[string]bool{}},
	}
	testMappings := []mapping{
		{Resource: "octopusdeploy_widget", Models: []string{"CreateWidgetCommand", "ModifyWidgetCommand"}},
		{Resource: "octopusdeploy_nuget_feed", Types: []string{"FeedResource.FeedType=NuGet"}},
	}
	c := testConfig()

	r := compare(a, resources, testMappings, []string{"FeedResource.FeedType"}, c)

	var got []string
	for _, g := range r.Gaps {
		got = append(got, g.Kind+" "+g.Resource+" "+g.API+" "+g.Property)
	}
	want := []string{
		"missing_property octopusdeploy_widget CreateWidgetCommand Colour",
		"missing_resource  CreateGadgetCommand ",
		"missing_resource  FeedResource.FeedType=Docker ",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("gaps:\n got %q\nwant %q", got, want)
	}

	colour := r.Gaps[0]
	if colour.Description != "The widget's colour." || !reflect.DeepEqual(colour.Enum, []string{"Red", "Blue"}) || colour.SuggestedAttribute != "colour" || colour.ResourceFile != "resource_widget.go" {
		t.Errorf("colour gap missing details: %+v", colour)
	}

	if !reflect.DeepEqual(r.UnmappedResources, []string{"octopusdeploy_unmapped"}) {
		t.Errorf("unmapped: %v", r.UnmappedResources)
	}
	if len(r.MappingProblems) != 1 || !strings.Contains(r.MappingProblems[0], "ModifyWidgetCommand") {
		t.Errorf("mapping problems: %v", r.MappingProblems)
	}
	if !reflect.DeepEqual(r.StaleIgnores, []string{`resources: api "CreateGoneCommand"`}) {
		t.Errorf("stale: %v", r.StaleIgnores)
	}
}

func TestReportMentionsEveryGap(t *testing.T) {
	a, _ := parseSwagger([]byte(testSwagger))
	resources := map[string]*providerResource{"octopusdeploy_widget": {Type: "octopusdeploy_widget", Attributes: map[string]bool{"name": true}}}
	r := compare(a, resources, []mapping{{Resource: "octopusdeploy_widget", Models: []string{"CreateWidgetCommand"}}}, nil, testConfig())

	report := renderMarkdown(r, "abc123")
	for _, want := range []string{"2099.1", "abc123", "CreateGadgetCommand", "`Colour`", "`environment_ids`", "The widget's colour."} {
		if !strings.Contains(report, want) {
			t.Errorf("report does not mention %q", want)
		}
	}
}

func TestLoadConfigRejectsEntriesWithoutReason(t *testing.T) {
	path := t.TempDir() + "/config.yaml"
	if err := os.WriteFile(path, []byte("resources:\n  - api: CreateThingCommand\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(path); err == nil {
		t.Error("expected an error for a resources entry without a reason")
	}
}

// TestRepositoryConfigLoads checks the real ignore file parses and every entry has what it needs.
func TestRepositoryConfigLoads(t *testing.T) {
	if _, err := loadConfig("schema-gaps.yaml"); err != nil {
		t.Fatal(err)
	}
}
