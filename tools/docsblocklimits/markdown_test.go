package main

import (
	"reflect"
	"testing"
)

const generatedPage = "## Schema\n" +
	"\n" +
	"### Optional\n" +
	"\n" +
	"- `authentication` (Block List) (see [below for nested schema](#nestedblock--authentication))\n" +
	"- `endpoint` (Block List) (see [below for nested schema](#nestedblock--endpoint))\n" +
	"- `retention_policy` (Block List, Deprecated) Sets the policy. (see [below for nested schema](#nestedblock--retention_policy))\n" +
	"- `tags` (Block Set) (see [below for nested schema](#nestedblock--tags))\n" +
	"- `name` (String) Not a block (Block List).\n" +
	"\n" +
	"<a id=\"nestedblock--endpoint\"></a>\n" +
	"### Nested Schema for `endpoint`\n" +
	"\n" +
	"Optional:\n" +
	"\n" +
	"- `authentication` (Block Set) (see [below for nested schema](#nestedblock--endpoint--authentication))\n" +
	"\n" +
	"<a id=\"nestedblock--endpoint--authentication\"></a>\n" +
	"### Nested Schema for `endpoint.authentication`\n" +
	"\n" +
	"- `script` (Block List) (see [below for nested schema](#nestedblock--endpoint--authentication--script))\n" +
	"\n" +
	"## Import\n" +
	"\n" +
	"- `authentication` (Block List) not schema docs\n"

var pageBlocks = map[string]limits{
	"authentication":                 {Max: 1},
	"endpoint":                       {},
	"retention_policy":               {Max: 1},
	"tags":                           {Min: 2},
	"endpoint.authentication":        {Max: 1},
	"endpoint.authentication.script": {Min: 1, Max: 1},
}

const expectedPage = "## Schema\n" +
	"\n" +
	"### Optional\n" +
	"\n" +
	"- `authentication` (Block List, Max: 1) (see [below for nested schema](#nestedblock--authentication))\n" +
	"- `endpoint` (Block List) (see [below for nested schema](#nestedblock--endpoint))\n" +
	"- `retention_policy` (Block List, Max: 1, Deprecated) Sets the policy. (see [below for nested schema](#nestedblock--retention_policy))\n" +
	"- `tags` (Block Set, Min: 2) (see [below for nested schema](#nestedblock--tags))\n" +
	"- `name` (String) Not a block (Block List).\n" +
	"\n" +
	"<a id=\"nestedblock--endpoint\"></a>\n" +
	"### Nested Schema for `endpoint`\n" +
	"\n" +
	"Optional:\n" +
	"\n" +
	"- `authentication` (Block Set, Max: 1) (see [below for nested schema](#nestedblock--endpoint--authentication))\n" +
	"\n" +
	"<a id=\"nestedblock--endpoint--authentication\"></a>\n" +
	"### Nested Schema for `endpoint.authentication`\n" +
	"\n" +
	"- `script` (Block List, Min: 1, Max: 1) (see [below for nested schema](#nestedblock--endpoint--authentication--script))\n" +
	"\n" +
	"## Import\n" +
	"\n" +
	"- `authentication` (Block List) not schema docs\n"

func TestRewriteMarkdownAddsLimitsByPath(t *testing.T) {
	got, unmatched := rewriteMarkdown(generatedPage, pageBlocks)
	if got != expectedPage {
		t.Errorf("unexpected output:\n%s", got)
	}
	if len(unmatched) != 0 {
		t.Errorf("unexpected unmatched blocks: %v", unmatched)
	}
}

func TestRewriteMarkdownIsIdempotent(t *testing.T) {
	once, _ := rewriteMarkdown(generatedPage, pageBlocks)
	twice, _ := rewriteMarkdown(once, pageBlocks)
	if once != twice {
		t.Errorf("second run changed the output:\n%s", twice)
	}
}

func TestRewriteMarkdownReplacesStaleLimits(t *testing.T) {
	got, _ := rewriteMarkdown("## Schema\n- `a` (Block Set, Min: 1, Max: 3, Deprecated) text", map[string]limits{"a": {Max: 1}})
	if want := "## Schema\n- `a` (Block Set, Max: 1, Deprecated) text"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRewriteMarkdownReportsUnmatchedBlocks(t *testing.T) {
	content := "## Schema\n\n### Nested Schema for `outer`\n\n- `missing` (Block List) text\n"
	got, unmatched := rewriteMarkdown(content, map[string]limits{})
	if got != content {
		t.Errorf("unmatched line was changed:\n%s", got)
	}
	if want := []string{"outer.missing"}; !reflect.DeepEqual(unmatched, want) {
		t.Errorf("got unmatched %v, want %v", unmatched, want)
	}
}

func TestLimitsFromDescriptions(t *testing.T) {
	tests := map[string]struct {
		descriptions []string
		want         limits
	}{
		"none":     {nil, limits{}},
		"at most":  {[]string{"set must contain at most 1 elements"}, limits{Max: 1}},
		"at least": {[]string{"list must contain at least 2 elements"}, limits{Min: 2}},
		"between": {[]string{
			"must have a configuration value as the provider has marked it as required",
			"list must contain at least 1 elements and at most 1 elements",
		}, limits{Min: 1, Max: 1}},
		"combined": {[]string{"list must contain at most 1 elements", "list must contain at least 1 elements"}, limits{Min: 1, Max: 1}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got := limitsFromDescriptions(test.descriptions); got != test.want {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
}
