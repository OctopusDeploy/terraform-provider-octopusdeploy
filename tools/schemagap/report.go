package main

import (
	"fmt"
	"sort"
	"strings"
)

const howToUse = `## How to work through this report

Give Claude one section at a time (a missing resource, or one provider resource's missing properties) with the
instructions below. Each entry lists where the server defines it and which provider files to change.

For each **missing property**, first decide whether the provider should expose it:

- Yes: add the attribute to the schema file (Optional; Optional + Computed with a zero-value default when the server
  fills it in), set it in Create and Update and read it back in Read in the resource file, extend the resource's
  acceptance tests (create, update, removal from config, import), and run ` + "`make docs`" + `. Follow CLAUDE.md.
- If "client struct lacks it" is shown, go-octopusdeploy needs the field first; stop and report that.
- No (internal, read-only in practice, or deliberately unsupported): add an entry with a reason to
  ` + "`tools/schemagap/schema-gaps.yaml`" + ` under ` + "`properties`" + `. If the provider already exposes it under
  another name, add an ` + "`aliases`" + ` entry instead.

For each **missing resource**, decide whether it is configuration a Terraform user manages:

- Yes: add a resource as CLAUDE.md describes (schema, resource, registration, acceptance tests) and add its entry
  to ` + "`tools/schemagap/mappings.go`" + `.
- No (runtime operations such as deployments and tasks, or features not meant for Terraform): add it to
  ` + "`tools/schemagap/schema-gaps.yaml`" + ` under ` + "`resources`" + ` with a reason.
`

func renderMarkdown(r result, commit string) string {
	var b strings.Builder
	resources, properties := splitGaps(r.Gaps)
	byResource := groupByResource(properties)

	b.WriteString("# Provider gap report\n\n")
	fmt.Fprintf(&b, "Octopus Server %s compared with the provider", r.ServerVersion)
	if commit != "" {
		fmt.Fprintf(&b, " at %s", commit)
	}
	b.WriteString(".\n\n")
	writeCounts(&b, r, len(resources), len(properties), len(byResource))
	b.WriteString("\n" + howToUse + "\n")

	b.WriteString("## Missing resources\n\n")
	if len(resources) == 0 {
		b.WriteString("None.\n\n")
	}
	for _, g := range resources {
		fmt.Fprintf(&b, "### `%s`\n\n", g.API)
		if strings.Contains(g.API, "=") {
			fmt.Fprintf(&b, "The server supports this type, and no provider resource manages it.\n\n")
		} else {
			fmt.Fprintf(&b, "The server can create this, and no provider resource manages it.\n\n")
		}
		writeEndpoints(&b, g.Endpoints)
		if len(g.Properties) > 0 {
			b.WriteString("| Property | Type | Required | Description |\n|---|---|---|---|\n")
			for _, p := range g.Properties {
				fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n", p.Name, p.Type, yesNo(p.Required), cell(p.Description))
			}
			b.WriteString("\n")
		}
	}

	b.WriteString("## Missing properties\n\n")
	if len(byResource) == 0 {
		b.WriteString("None.\n\n")
	}
	for _, resource := range sortedKeys(byResource) {
		gaps := byResource[resource]
		fmt.Fprintf(&b, "### `%s`\n\n", resource)
		fmt.Fprintf(&b, "- Resource file: `%s`\n- Schema file: `%s`\n\n", orUnknown(gaps[0].ResourceFile), orUnknown(gaps[0].SchemaFile))
		b.WriteString("| Property | Suggested attribute | Type | Found in | Notes |\n|---|---|---|---|---|\n")
		for _, g := range gaps {
			fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s | %s |\n", g.Property, g.SuggestedAttribute, orUnknown(propertyType(g)), strings.Join(g.Sources, ", "), cell(notes(g)))
		}
		b.WriteString("\n")
		for _, g := range gaps {
			if g.Description == "" && len(g.Enum) == 0 {
				continue
			}
			fmt.Fprintf(&b, "- `%s`", g.Property)
			if g.Description != "" {
				fmt.Fprintf(&b, ": %s", oneLine(g.Description))
			}
			if len(g.Enum) > 0 {
				fmt.Fprintf(&b, " Values: %s.", strings.Join(g.Enum, ", "))
			}
			b.WriteString("\n")
		}
		writeEndpoints(&b, resourceEndpoints(gaps))
	}

	writeList(&b, "Unmapped provider resources", "Add an entry to `tools/schemagap/mappings.go` for each, so they are checked.", r.UnmappedResources)
	writeList(&b, "Mapping problems", "Update `tools/schemagap/mappings.go`; the server may have renamed or removed these.", r.MappingProblems)
	writeList(&b, "Stale ignore entries", "These matched nothing. Remove them from `tools/schemagap/schema-gaps.yaml` if the gap is gone.", r.StaleIgnores)
	return b.String()
}

// renderSummary is the short version shown on the workflow run page.
func renderSummary(r result, commit string) string {
	var b strings.Builder
	resources, properties := splitGaps(r.Gaps)
	byResource := groupByResource(properties)
	fmt.Fprintf(&b, "## Provider gap report\n\nOctopus Server %s compared with the provider", r.ServerVersion)
	if commit != "" {
		fmt.Fprintf(&b, " at %s", commit)
	}
	b.WriteString(". The full report is in the run's artifacts.\n\n")
	writeCounts(&b, r, len(resources), len(properties), len(byResource))
	if len(resources) > 0 {
		b.WriteString("\n**Missing resources:** ")
		names := make([]string, len(resources))
		for i, g := range resources {
			names[i] = "`" + g.API + "`"
		}
		b.WriteString(strings.Join(names, ", ") + "\n")
	}
	if len(byResource) > 0 {
		b.WriteString("\n| Resource | Missing properties |\n|---|---|\n")
		for _, resource := range sortedKeys(byResource) {
			names := make([]string, len(byResource[resource]))
			for i, g := range byResource[resource] {
				names[i] = g.Property
			}
			fmt.Fprintf(&b, "| `%s` | %s |\n", resource, strings.Join(names, ", "))
		}
	}
	return b.String()
}

func writeCounts(b *strings.Builder, r result, resources, properties, propertyResources int) {
	b.WriteString("| | Count |\n|---|---|\n")
	fmt.Fprintf(b, "| Missing resources | %d |\n", resources)
	fmt.Fprintf(b, "| Missing properties | %d (in %d resources) |\n", properties, propertyResources)
	fmt.Fprintf(b, "| Unmapped provider resources | %d |\n", len(r.UnmappedResources))
	fmt.Fprintf(b, "| Mapping problems | %d |\n", len(r.MappingProblems))
	fmt.Fprintf(b, "| Stale ignore entries | %d |\n", len(r.StaleIgnores))
}

func splitGaps(gaps []gap) (resources, properties []gap) {
	for _, g := range gaps {
		if g.Kind == "missing_resource" {
			resources = append(resources, g)
		} else {
			properties = append(properties, g)
		}
	}
	return resources, properties
}

func groupByResource(gaps []gap) map[string][]gap {
	grouped := map[string][]gap{}
	for _, g := range gaps {
		grouped[g.Resource] = append(grouped[g.Resource], g)
	}
	return grouped
}

func propertyType(g gap) string {
	if g.Type != "" {
		return g.Type
	}
	return g.ClientGoType
}

func notes(g gap) string {
	var parts []string
	if g.Required {
		parts = append(parts, "required by the server")
	}
	if g.ClientStruct != "" {
		parts = append(parts, fmt.Sprintf("client field `%s.%s`", g.ClientStruct, g.ClientField))
	} else if g.API != "" {
		parts = append(parts, fmt.Sprintf("swagger model `%s`", g.API))
	}
	if g.ClientMissing {
		parts = append(parts, "client struct lacks it")
	}
	return strings.Join(parts, "; ")
}

func resourceEndpoints(gaps []gap) []string {
	seen := map[string]bool{}
	for _, g := range gaps {
		for _, e := range g.Endpoints {
			seen[e] = true
		}
	}
	return sortedKeys(seen)
}

func writeEndpoints(b *strings.Builder, endpoints []string) {
	if len(endpoints) == 0 {
		b.WriteString("\n")
		return
	}
	b.WriteString("\n<details><summary>Endpoints</summary>\n\n")
	for _, e := range endpoints {
		fmt.Fprintf(b, "- `%s`\n", e)
	}
	b.WriteString("\n</details>\n\n")
}

func writeList(b *strings.Builder, title, hint string, items []string) {
	fmt.Fprintf(b, "## %s\n\n", title)
	if len(items) == 0 {
		b.WriteString("None.\n\n")
		return
	}
	sort.Strings(items)
	b.WriteString(hint + "\n\n")
	for _, item := range items {
		fmt.Fprintf(b, "- %s\n", item)
	}
	b.WriteString("\n")
}

func cell(s string) string {
	return strings.ReplaceAll(oneLine(s), "|", "\\|")
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func yesNo(v bool) string {
	if v {
		return "yes"
	}
	return ""
}

func orUnknown(s string) string {
	if s == "" {
		return "unknown"
	}
	return s
}
