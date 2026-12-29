//go:build !functional && !integration

package plugin_test

import (
	"testing"

	"github.com/evcorehq/ocppapi/internal/plugin"
)

func TestText(t *testing.T) {
	t.Parallel()

	const want = "One line.\n\nAnother."

	if got := plugin.Text(" One\n line.\n\n Another.\n"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
