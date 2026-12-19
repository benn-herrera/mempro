// Package directive reads the directive files under a store's directives
// directory. Every backend keeps them there as plain files, so every
// backend reads them through this one reader.
package directive

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"mempro/internal/frontmatter"
	"mempro/internal/memops"
)

// DirName is the directives directory's name under the store directory.
const DirName = "directives"

// Dir returns the directives directory under the store directory home.
func Dir(home string) string {
	return filepath.Join(home, DirName)
}

// DefaultsFile and UserFile name the store-wide directive files in the
// directives directory; ProjectFile is each project's own, in a
// subdirectory named by project ID.
const (
	DefaultsFile = "defaults.md"
	UserFile     = "user.md"
	ProjectFile  = "project.md"
)

// Sections returns project's Layer E directive bodies from dir, in render
// order: defaults, user, then the project's own. A missing or empty file
// contributes nothing. A file that cannot be read is left out and its
// error joined into the returned error; the sections that were read are
// returned alongside it.
func Sections(dir string, project memops.ProjectMeta) ([]memops.DirectiveSection, error) {
	sources := []struct {
		header string
		path   string
	}{
		{"defaults", filepath.Join(dir, DefaultsFile)},
		{"user", filepath.Join(dir, UserFile)},
		{"project: " + project.Name, filepath.Join(dir, project.ID, ProjectFile)},
	}
	var out []memops.DirectiveSection
	var errs []error
	for _, src := range sources {
		data, err := os.ReadFile(src.path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("read %s: %w", src.path, err))
			continue
		}
		if body := stripFrontmatter(string(data)); body != "" {
			out = append(out, memops.DirectiveSection{Header: src.header, Body: body})
		}
	}
	return out, errors.Join(errs...)
}

// stripFrontmatter returns content with a leading frontmatter block
// removed; content without a well-formed block is returned unchanged,
// since directive files treat frontmatter as optional.
func stripFrontmatter(content string) string {
	_, body, err := frontmatter.Split([]byte(content))
	if err != nil {
		return content
	}
	return body
}
