package directive

import "testing"

// TestStripFrontmatter exercises the YAML-frontmatter trimming used by
// directive loading.
func TestStripFrontmatter(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "no frontmatter", in: "# heading\nbody\n", want: "# heading\nbody\n"},
		{name: "frontmatter stripped", in: "---\nfoo: bar\n---\nbody\n", want: "body\n"},
		{name: "frontmatter with blank line after close", in: "---\nfoo: bar\n---\n\nbody\n", want: "body\n"},
		{name: "leading delimiter without close", in: "---\nfoo: bar\nbody", want: "---\nfoo: bar\nbody"},
		{name: "embedded triple-dash in body left alone", in: "---\nfoo: bar\n---\nbody\n```\n---\n```\n", want: "body\n```\n---\n```\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := stripFrontmatter(tc.in)
			if got != tc.want {
				t.Errorf("stripFrontmatter:\n got: %q\nwant: %q", got, tc.want)
			}
		})
	}
}
