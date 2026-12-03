package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// gap is one thing the server supports that the provider does not, and is not in the ignore file.
type gap struct {
	// Kind is "missing_resource" (the server can create something no provider resource manages) or
	// "missing_property" (a provider resource does not expose a property of the object it manages).
	Kind string `json:"kind"`
	// API is the create model or type ("FeedResource.FeedType=PyPi") for a missing resource, or the swagger model
	// or client struct holding a missing property.
	API string `json:"api"`
	// Resource is the provider resource missing the property.
	Resource string `json:"resource,omitempty"`
	Property string `json:"property,omitempty"`
	// Sources says where the property was found: "swagger", "client" or both.
	Sources            []string          `json:"sources,omitempty"`
	Type               string            `json:"type,omitempty"`
	Description        string            `json:"description,omitempty"`
	Enum               []string          `json:"enum,omitempty"`
	Required           bool              `json:"required,omitempty"`
	SuggestedAttribute string            `json:"suggested_attribute,omitempty"`
	ClientStruct       string            `json:"client_struct,omitempty"`
	ClientField        string            `json:"client_field,omitempty"`
	ClientGoType       string            `json:"client_go_type,omitempty"`
	ClientMissing      bool              `json:"client_missing,omitempty"`
	ResourceFile       string            `json:"resource_file,omitempty"`
	SchemaFile         string            `json:"schema_file,omitempty"`
	Endpoints          []string          `json:"endpoints,omitempty"`
	Properties         []propertySummary `json:"properties,omitempty"`
}

type propertySummary struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Required    bool   `json:"required,omitempty"`
	Description string `json:"description,omitempty"`
}

// result is everything the report shows.
type result struct {
	ServerVersion string `json:"server_version"`
	Gaps          []gap  `json:"gaps"`
	// UnmappedResources are provider resources with no entry in mappings.go, so they were not checked.
	UnmappedResources []string `json:"unmapped_resources"`
	// MappingProblems are mapping entries that point at swagger models or types the server no longer has.
	MappingProblems []string `json:"mapping_problems"`
	// StaleIgnores are ignore file entries that matched nothing.
	StaleIgnores []string `json:"stale_ignores"`
}

func compare(a *api, resources map[string]*providerResource, mappings []mapping, discriminators []string, c *config) result {
	r := result{ServerVersion: a.Version}
	byResource := map[string]mapping{}
	for _, m := range mappings {
		byResource[m.Resource] = m
		if _, ok := resources[m.Resource]; !ok {
			r.MappingProblems = append(r.MappingProblems, fmt.Sprintf("%s is in mappings.go but the provider does not register it", m.Resource))
		}
	}

	for _, name := range sortedKeys(resources) {
		m, ok := byResource[name]
		if !ok {
			r.UnmappedResources = append(r.UnmappedResources, name)
			continue
		}
		r.Gaps = append(r.Gaps, propertyGaps(a, resources[name], m, c, &r.MappingProblems)...)
	}

	r.Gaps = append(r.Gaps, missingResourceGaps(a, mappings, c, &r.MappingProblems)...)
	r.Gaps = append(r.Gaps, missingTypeGaps(a, mappings, discriminators, c, &r.MappingProblems)...)
	r.StaleIgnores = c.staleEntries()
	return r
}

func propertyGaps(a *api, pr *providerResource, m mapping, c *config, problems *[]string) []gap {
	found := map[string]*gap{}
	var order []string
	add := func(property string, g gap) *gap {
		if existing, ok := found[property]; ok {
			return existing
		}
		found[property] = &g
		order = append(order, property)
		return found[property]
	}

	for _, model := range m.Models {
		if _, ok := a.Models[model]; !ok {
			*problems = append(*problems, fmt.Sprintf("%s maps to swagger model %s, which the server does not have", m.Resource, model))
			continue
		}
		required := map[string]bool{}
		for _, name := range a.Models[model].Required {
			required[name] = true
		}
		for _, name := range sortedKeys(a.writableProperties(model)) {
			if covered(pr, name, c) {
				continue
			}
			p := a.Models[model].Properties[name]
			g := add(name, gap{
				Kind: "missing_property", API: model, Resource: m.Resource, Property: name,
				Type: describeType(p), Description: p.Description, Enum: p.Enum, Required: required[name],
				SuggestedAttribute: snakeCase(name), ResourceFile: pr.ResourceFile, SchemaFile: pr.SchemaFile,
				Endpoints: a.Endpoints[model],
			})
			g.Sources = appendUnique(g.Sources, "swagger")
		}
	}

	clientHas := map[string]bool{}
	for _, value := range m.Client {
		for _, f := range clientFields(value) {
			clientHas[f.JSONName] = true
			if covered(pr, f.JSONName, c) {
				continue
			}
			g := add(f.JSONName, gap{
				Kind: "missing_property", API: f.Struct, Resource: m.Resource, Property: f.JSONName,
				SuggestedAttribute: snakeCase(f.JSONName), ResourceFile: pr.ResourceFile, SchemaFile: pr.SchemaFile,
			})
			g.Sources = appendUnique(g.Sources, "client")
			g.ClientStruct, g.ClientField, g.ClientGoType = f.Struct, f.GoName, f.GoType
		}
	}

	gaps := make([]gap, 0, len(order))
	for _, property := range order {
		g := found[property]
		if c.propertyIgnored(m.Resource, property) {
			continue
		}
		// A property the client struct lacks needs a go-octopusdeploy change before the provider can expose it.
		g.ClientMissing = len(m.Client) > 0 && !clientHas[property]
		gaps = append(gaps, *g)
	}
	return gaps
}

func missingResourceGaps(a *api, mappings []mapping, c *config, problems *[]string) []gap {
	handled := map[string]bool{}
	for _, m := range mappings {
		for _, model := range append(append([]string{}, m.Models...), m.Covers...) {
			handled[model] = true
		}
		for _, model := range m.Covers {
			if _, ok := a.Models[model]; !ok {
				*problems = append(*problems, fmt.Sprintf("%s covers swagger model %s, which the server does not have", m.Resource, model))
			}
		}
	}

	var gaps []gap
	for _, model := range a.CreateModels {
		if handled[model] {
			continue
		}
		if _, ignored := c.resourceIgnored(model); ignored {
			continue
		}
		g := gap{Kind: "missing_resource", API: model, Endpoints: a.Endpoints[model]}
		required := map[string]bool{}
		for _, name := range a.Models[model].Required {
			required[name] = true
		}
		for _, name := range sortedKeys(a.writableProperties(model)) {
			p := a.Models[model].Properties[name]
			g.Properties = append(g.Properties, propertySummary{Name: name, Type: describeType(p), Required: required[name], Description: p.Description})
		}
		gaps = append(gaps, g)
	}
	return gaps
}

func missingTypeGaps(a *api, mappings []mapping, discriminators []string, c *config, problems *[]string) []gap {
	handled := map[string]bool{}
	for _, m := range mappings {
		for _, t := range m.types() {
			handled[t] = true
		}
	}

	var gaps []gap
	known := map[string]bool{}
	for _, discriminator := range discriminators {
		values, ok := a.enumValues(discriminator)
		if !ok {
			*problems = append(*problems, fmt.Sprintf("type property %s is not an enum in the swagger document", discriminator))
			continue
		}
		model, _, _ := strings.Cut(discriminator, ".")
		for _, value := range values {
			key := discriminator + "=" + value
			known[key] = true
			if handled[key] {
				continue
			}
			if _, ignored := c.resourceIgnored(key); ignored {
				continue
			}
			gaps = append(gaps, gap{Kind: "missing_resource", API: key, Endpoints: a.Endpoints[model]})
		}
	}
	for _, m := range mappings {
		for _, t := range m.types() {
			if !known[t] {
				*problems = append(*problems, fmt.Sprintf("%s maps to type %s, which the server does not list", m.Resource, t))
			}
		}
	}
	return gaps
}

// covered reports whether the provider resource has an attribute for the API property.
func covered(pr *providerResource, property string, c *config) bool {
	for _, candidate := range attributeCandidates(property) {
		if pr.Attributes[candidate] {
			return true
		}
	}
	for _, attribute := range c.aliasesFor(pr.Type, property) {
		if pr.Attributes[attribute] {
			c.markAliasUsed(pr.Type, property, attribute)
			return true
		}
	}
	return false
}

// attributeCandidates lists the attribute names the provider conventionally uses for an API property:
// "UseGuidedFailure" is "use_guided_failure", and "EnvironmentIds" is "environment_ids" or "environments".
func attributeCandidates(property string) []string {
	name := snakeCase(property)
	candidates := []string{name}
	if base, ok := strings.CutSuffix(name, "_ids"); ok {
		candidates = append(candidates, base+"s")
	}
	return candidates
}

// snakeCase converts an API property name to Terraform style: "AWSAccountId" becomes "aws_account_id".
func snakeCase(s string) string {
	runes := []rune(s)
	var b strings.Builder
	for i, r := range runes {
		if unicode.IsUpper(r) {
			previousLower := i > 0 && (unicode.IsLower(runes[i-1]) || unicode.IsDigit(runes[i-1]))
			acronymEnd := i > 0 && unicode.IsUpper(runes[i-1]) && i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if previousLower || acronymEnd {
				b.WriteByte('_')
			}
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func appendUnique(values []string, value string) []string {
	for _, v := range values {
		if v == value {
			return values
		}
	}
	values = append(values, value)
	sort.Strings(values)
	return values
}
