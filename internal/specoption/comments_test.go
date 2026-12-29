//go:build !functional && !integration

package specoption_test

import (
	"io/fs"
	"os"
	"regexp"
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

	protos := os.DirFS("../../proto")

	err := fs.WalkDir(protos, ".", func(
		path string, entry fs.DirEntry, err error,
	) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".proto") {
			return err
		}

		text, err := fs.ReadFile(protos, path)
		for _, comment := range comments(string(text)) {
			if found := markup.FindString(comment); found != "" {
				t.Errorf("%s: %q in %q", path, found, comment)
			}
		}

		return err //nolint:wrapcheck // the test reports it
	})
	if err != nil {
		t.Fatal(err)
	}
}
