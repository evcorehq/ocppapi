//go:build !functional && !integration

package plugin_test

import (
	"errors"
	"math"
	"testing"

	"github.com/evcorehq/ocppapi/internal/plugin"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// fileName is the file that the tests write.
const fileName = "a.json"

// newRun returns a run of a plugin without a proto.
func newRun(t *testing.T) *protogen.Plugin {
	t.Helper()

	var options protogen.Options

	run, err := options.New(new(pluginpb.CodeGeneratorRequest))
	if err != nil {
		t.Fatal(err)
	}

	return run
}

func TestText(t *testing.T) {
	t.Parallel()

	const want = "One line.\n\nAnother."

	if got := plugin.Text(" One\n line.\n\n Another.\n"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The error names the field.
func TestUnsupported(t *testing.T) {
	t.Parallel()

	field := new(protogen.Field)
	field.Desc = new(durationpb.Duration).ProtoReflect().Descriptor().
		Fields().ByName("nanos")

	const want = "unsupported field type: google.protobuf.Duration.nanos"

	err := plugin.Unsupported(field)
	if !errors.Is(err, plugin.ErrUnsupported) || err.Error() != want {
		t.Errorf("got %v, want %s", err, want)
	}
}

// The file has the value as it is: no escape of "<".
func TestWriteJSON(t *testing.T) {
	t.Parallel()

	run := newRun(t)

	err := plugin.WriteJSON(run, fileName, []string{"<"})
	if err != nil {
		t.Fatal(err)
	}

	for _, file := range run.Response().GetFile() {
		if file.GetName() != fileName ||
			file.GetContent() != "[\n  \"<\"\n]\n" {
			t.Errorf("got %v", file)
		}
	}
}

func TestWriteJSON_error(t *testing.T) {
	t.Parallel()

	err := plugin.WriteJSON(newRun(t), fileName, math.NaN())
	if err == nil {
		t.Error("no error for a value without JSON")
	}
}
