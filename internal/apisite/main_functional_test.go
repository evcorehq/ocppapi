//go:build !unit && !integration

package main

import (
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	// The protos of every page.
	_ "github.com/evcorehq/ocppapi/admin"
	_ "github.com/evcorehq/ocppapi/command"
	_ "github.com/evcorehq/ocppapi/data"
	_ "github.com/evcorehq/ocppapi/events"
	_ "github.com/evcorehq/ocppapi/gateway"
	_ "github.com/evcorehq/ocppapi/ocpp16/data"
	_ "github.com/evcorehq/ocppapi/ocpp16/decider"
	_ "github.com/evcorehq/ocppapi/ocpp16/events"
	_ "github.com/evcorehq/ocppapi/ocpp201/data"
	_ "github.com/evcorehq/ocppapi/ocpp201/decider"
	_ "github.com/evcorehq/ocppapi/ocpp201/events"
	_ "github.com/evcorehq/ocppapi/ocpp21/data"
	_ "github.com/evcorehq/ocppapi/ocpp21/decider"
	_ "github.com/evcorehq/ocppapi/ocpp21/events"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

// commandName is the first argument of the program.
const commandName = "apisite"

// quote stands around the value of an HTML attribute.
const quote = `"`

// ownMode is the mode of a file that only the test reads.
const ownMode = 0o600

// newImage returns the protos of this module as an image. Its files have one
// comment: the one of the first message of the gateway contract.
func newImage(t *testing.T) []byte {
	t.Helper()

	set := new(descriptorpb.FileDescriptorSet)

	protoregistry.GlobalFiles.RangeFiles(
		func(file protoreflect.FileDescriptor) bool {
			source := protodesc.ToFileDescriptorProto(file)
			if file.Package() == root+"gateway.v1" {
				source.SourceCodeInfo = comments()
			}

			set.File = append(set.GetFile(), source)

			return true
		},
	)

	image, err := proto.Marshal(set)
	if err != nil {
		t.Fatal(err)
	}

	return image
}

// comments returns the comments of the first message of a file.
func comments() *descriptorpb.SourceCodeInfo {
	const text = " It holds a < b:\n\n   - One\n   - Two\n"

	// A span has a line, a start column and an end column.
	const positions = 3

	//nolint:exhaustruct_v5 // no comment follows the message
	location := &descriptorpb.SourceCodeInfo_Location{
		Path:                    firstMessage(),
		Span:                    make([]int32, positions),
		LeadingComments:         new(text),
		LeadingDetachedComments: []string{" The introduction.\n"},
	}

	return &descriptorpb.SourceCodeInfo{
		Location: []*descriptorpb.SourceCodeInfo_Location{location},
	}
}

// firstMessage returns the path of the first message of a file: element 0 of
// field 4, message_type, of FileDescriptorProto.
func firstMessage() []int32 {
	const (
		messageType = 4
		first       = 0
	)

	return []int32{messageType, first}
}

// write runs the command and returns the pages, by name.
func write(t *testing.T) map[string]string {
	t.Helper()

	folder := t.TempDir()
	image := save(t, folder, "image", newImage(t))
	site := filepath.Join(folder, "site")

	err := run([]string{commandName, image, site})
	if err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(site)
	if err != nil {
		t.Fatal(err)
	}

	result := map[string]string{}

	for _, entry := range entries {
		//nolint:gosec // the test wrote the file
		content, err := os.ReadFile(filepath.Join(site, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}

		result[entry.Name()] = string(content)
	}

	return result
}

// Every link inside the site has a target. "make site" adds the files that
// the command does not write.
func TestRun_links(t *testing.T) {
	t.Parallel()

	site := write(t)
	for _, name := range []string{
		"openapi.json", "asyncapi.json", "scalar.js",
	} {
		site[name] = ""
	}

	const all = -1

	link := regexp.MustCompile(`(?:href|src)="[^"]*"`)

	for name, content := range site {
		for _, match := range link.FindAllString(content, all) {
			_, address, _ := strings.Cut(strings.Trim(match, quote), quote)
			if !hasTarget(site, name, address) {
				t.Errorf("%s: no target for %s", name, address)
			}
		}
	}
}

// hasTarget reports whether a link of the page has a target. It does not
// follow a link to another site.
func hasTarget(site map[string]string, page, link string) bool {
	if strings.HasPrefix(link, "https://") {
		return true
	}

	file, anchor, _ := strings.Cut(link, "#")
	content, found := site[cmp.Or(file, page)]

	return found &&
		(anchor == "" || strings.Contains(content, "id="+quote+anchor+quote))
}

// A page shows the operations, the types and the comments of its protos.
func TestRun_content(t *testing.T) {
	t.Parallel()

	site := write(t)

	for name, parts := range map[string][]string{
		"queue.html": {
			"The introduction.", "It holds a &lt; b:", "<li>One",
			"one of body", "repeated string", "google.protobuf.Timestamp",
		},
		"commands.html": {
			"CommandService", "RESET_ENUM_TYPE_SOFT", "<code>Soft</code>",
			`href="ocpp21.html#ocpp21.types.v1.StatusInfoType"`,
		},
		"reports.html": {"EventsService", "DataService", "stream of"},
		"ocpp16.html":  {"DeciderService"},
		"mcp.html":     {"Reset", "read-only"},
		"rest.html":    {"openapi.json"},
	} {
		for _, part := range parts {
			if !strings.Contains(site[name], part) {
				t.Errorf("%s does not hold %q", name, part)
			}
		}
	}
}

// Each list of types in the contents of a page has its own name, and the lists
// have a fixed order.
func TestRun_typeLists(t *testing.T) {
	t.Parallel()

	const all = -1

	page := write(t)["administration.html"]
	list := regexp.MustCompile(`<summary>Types of [^<]*</summary>`)
	want := []string{
		"<summary>Types of AdministrationService</summary>",
		"<summary>Types of OperatorService</summary>",
	}

	got := list.FindAllString(page, all)
	if !slices.Equal(got, want) {
		t.Errorf("lists of types: got %q, want %q", got, want)
	}
}

func TestRun_refuses(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	broken := save(t, folder, "broken", []byte("no image"))
	empty := save(t, folder, "empty", nil)
	good := save(t, folder, "good", newImage(t))

	for name, args := range map[string][]string{
		"arguments":  {commandName},
		"no image":   {commandName, filepath.Join(folder, "no"), folder},
		"not a file": {commandName, broken, folder},
		"no package": {commandName, empty, folder},
		"no folder":  {commandName, good, broken},
	} {
		if run(args) == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// save writes a file and returns its path.
func save(t *testing.T, folder, name string, content []byte) string {
	t.Helper()

	path := filepath.Join(folder, name)

	err := os.WriteFile(path, content, ownMode)
	if err != nil {
		t.Fatal(err)
	}

	return path
}

// The image must hold every file that another one imports.
func TestReadImage_missingImport(t *testing.T) {
	t.Parallel()

	//nolint:exhaustruct_v5 // the file only has an import
	file := &descriptorpb.FileDescriptorProto{
		Name:       new("a.proto"),
		Dependency: []string{"b.proto"},
	}

	image, err := proto.Marshal(&descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{file},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = readImage(image)
	if err == nil {
		t.Error("no error")
	}
}

func TestNewArguments_noSchema(t *testing.T) {
	t.Parallel()

	_, err := newArguments([]byte("no JSON"))
	if err == nil {
		t.Error("no error")
	}
}
