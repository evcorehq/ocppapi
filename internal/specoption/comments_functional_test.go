//go:build !unit && !integration

package specoption_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// comments returns the text of each block of comment lines of a proto.
func comments(text string) []string {
	var (
		result []string
		block  strings.Builder
	)

	for line := range strings.Lines(text + "\n") {
		comment, isComment := strings.CutPrefix(strings.TrimSpace(line), "//")
		if isComment {
			block.WriteString(comment)

			continue
		}

		result = append(result, block.String())
		block.Reset()
	}

	return result
}

// The text of the spec comes from AsciiDoc files. The documents of the API show
// a comment as it is, so none keeps the marks of AsciiDoc: a line break, bold
// or italic text, a reference or a picture.
func TestComments_noMarkup(t *testing.T) {
	t.Parallel()

	markup := regexp.MustCompile(
		` \+( |$)|\*\w[^*]*\*|(^|[\s(])_\w+_|<<|>>|image::|\\\||` +
			`\b(ref|configkey|cmn)[-_]\w`,
	)

	for path, text := range protos(t) {
		for _, comment := range comments(text) {
			// The one plus sign that is no line break: StreamDataElementType.
			comment = strings.ReplaceAll(comment, "basetime + t", "")
			if found := markup.FindString(comment); found != "" {
				t.Errorf("%s: %q in %q", path, found, comment)
			}
		}
	}
}

// protos returns the text of each proto of this module, by its path.
func protos(t *testing.T) map[string]string {
	t.Helper()

	result := map[string]string{}

	for _, path := range slices.Concat(
		glob(t, "../../proto/ocppapi/*/v1/*.proto"),
		glob(t, "../../proto/ocppapi/*/*/v1/*.proto"),
	) {
		text, err := os.ReadFile(path) //nolint:gosec // a file of this module
		if err != nil {
			t.Fatal(err)
		}

		result[path] = string(text)
	}

	return result
}

// glob returns the files with the pattern. There is at least one.
func glob(t *testing.T, pattern string) []string {
	t.Helper()

	paths, err := filepath.Glob(pattern)
	if err != nil || paths == nil {
		t.Fatalf("no file %s: %v", pattern, err)
	}

	return paths
}
