package testutil

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// limits matches how a comment gives the largest length of a text or a list.
// OCPP 1.6 has it in the type: CiString50 or string[0..255].
var limits = regexp.MustCompile(
	`(?:(?i:at most) |CiString|string of length |string\[(?:0\.\.)?)` +
		`([0-9]+)( items)?`,
)

// declaration matches the first line of a message or of a field in a proto. The
// protos have no message inside another one.
var declaration = regexp.MustCompile(
	`^message (\w+)|^(?:(?:optional|repeated) )?[\w.]+ (\w+) = [0-9]+`,
)

const (
	// onlyIn2 starts the comment of a field of the Command API that OCPP 2.x
	// requires and a station of OCPP 1.6 may leave out.
	onlyIn2 = "Required in OCPP 2.x."
	// requiredHere starts the comment of a field that the Decider API always
	// has, and the spec does not.
	requiredHere = "Required here, optional in the spec: "
)

// comments holds the comment of each field, by its full name.
type comments map[protoreflect.FullName]string

// commentsOf reads the comments of a proto of this module. The generated Go
// code does not hold them.
func commentsOf(t *testing.T, file protoreflect.FileDescriptor) comments {
	t.Helper()

	text, err := os.ReadFile(filepath.Join(protos(t), file.Path()))
	if err != nil {
		t.Fatal(err)
	}

	var (
		message protoreflect.FullName
		comment string
	)

	found := make(comments)

	for line := range strings.Lines(string(text)) {
		line = strings.TrimSpace(line)

		words, isComment := strings.CutPrefix(line, "// ")
		if isComment {
			comment += words + " "

			continue
		}

		const messageName, fieldName = 1, 2

		match := declaration.FindStringSubmatch(line)
		switch {
		case match == nil:
		case match[messageName] != "":
			message = file.Package().Append(
				protoreflect.Name(match[messageName]),
			)
		default:
			name := message.Append(protoreflect.Name(match[fieldName]))
			found[name] = comment
		}

		comment = ""
	}

	return found
}

// protos returns the folder of the protos. A test runs in the folder of its
// package.
func protos(t *testing.T) string {
	t.Helper()

	folder, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	for {
		found := filepath.Join(folder, "proto")

		_, err = os.Stat(filepath.Join(found, "http.yaml"))
		if err == nil {
			return found
		}

		if folder == filepath.Dir(folder) {
			t.Fatal("no folder proto above the test")
		}

		folder = filepath.Dir(folder)
	}
}

// checkComment checks that the comment of a field says whether the class
// requires it, and how long it may be.
func checkComment(
	t *testing.T, field protoreflect.FieldDescriptor, class schema,
	comment string,
) {
	t.Helper()

	name := field.JSONName()

	starts := []string{"Optional.", requiredHere}
	if slices.Contains(class.Required, name) {
		starts = []string{"Required.", onlyIn2}
	}

	if !slices.ContainsFunc(starts, func(start string) bool {
		return strings.HasPrefix(comment, start)
	}) {
		t.Errorf("%s: comment %q, want it to start with one of %q",
			field.FullName(), comment, starts)
	}

	got := limitsIn(comment)
	want := limitsOf(class.Properties[name])

	if !slices.Equal(got, want) {
		t.Errorf("%s: comment has the limits %q, want %q", field.FullName(),
			got, want)
	}
}

// limitsIn returns the limits that a comment gives, in the words of limitsOf.
func limitsIn(comment string) []string {
	const all = -1

	matches := limits.FindAllStringSubmatch(comment, all)
	found := make([]string, len(matches))

	for index, match := range matches {
		const length, items = 1, 2

		unit := match[items]
		if unit == "" {
			unit = " characters"
		}

		found[index] = match[length] + unit
	}

	slices.Sort(found)

	return found
}

// limitsOf returns the limits of a field in its schema, sorted.
func limitsOf(property schema) []string {
	var found []string

	text := property
	if property.Items != nil {
		text = *property.Items
	}

	if text.MaxLength != nil {
		found = append(found,
			fmt.Sprintf("%d characters", *text.MaxLength))
	}

	if property.MaxItems != nil {
		found = append(found,
			fmt.Sprintf("%d items", *property.MaxItems))
	}

	slices.Sort(found)

	return found
}
