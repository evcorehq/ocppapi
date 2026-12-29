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

// The text of a list says more than how many items it can have.
func TestComments_listText(t *testing.T) {
	t.Parallel()

	limit := regexp.MustCompile(
		`^ (Optional|Required)\.( At (least|most) \d+ items\.)+$`,
	)

	for path, text := range protos(t) {
		for _, comment := range comments(text) {
			if limit.MatchString(comment) {
				t.Errorf("%s: a field has only %q", path, comment)
			}
		}
	}
}

// The text of an enumeration value says more than its name.
func TestComments_valueText(t *testing.T) {
	t.Parallel()

	const (
		all   = -1
		name  = 1
		value = 2
	)

	enumValue := regexp.MustCompile(
		`(?m)^  // (.+)\.\n.*spec_value\) = "(.*)"`,
	)

	// The spec has no text for a day of the week, and none for the operation
	// mode Idle.
	noText := []string{
		"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday",
		"Sunday", "Idle",
	}

	for path, text := range protos(t) {
		for _, match := range enumValue.FindAllStringSubmatch(text, all) {
			if match[name] == match[value] &&
				!slices.Contains(noText, match[value]) {
				t.Errorf("%s: the text of %s is its name", path, match[value])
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
