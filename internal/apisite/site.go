package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"maps"
	"slices"
	"strings"

	"github.com/evcorehq/ocppapi/mcp"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// The templates that several pages use.
const (
	overviewTemplate = "overview"
	restTemplate     = "rest"
	protoTemplate    = "protos"
	queueTemplate    = "queue"
	toolsTemplate    = "tools"
)

// separator stands between the parts of a proto name.
const separator = "."

// slash separates the parts of the name of a method.
const slash = "/"

// typesPackage is the part of a package name that holds the data types.
const typesPackage = "types"

// errNoPackage is the error of an image without a package that a page needs.
var errNoPackage = errors.New("the image has no such package")

// assets holds the templates and the style sheets.
//
//go:embed assets
var assets embed.FS

// page is a page of the site.
type page struct {
	// File is the name of the page, and its address.
	File string
	// Title is the heading of the page. Label is its name in the menu.
	Title string
	Label string
	// Summary says in one sentence what the page holds.
	Summary string
	// Template is the template of the content.
	Template string
	// Packages are the proto packages that the page shows, in this order.
	Packages []protoreflect.FullName
}

// view is what the templates read.
type view struct {
	page

	Pages []page
	Files []protoFile
	Tools []tool
}

// tool is an MCP tool, as its page shows it.
type tool struct {
	mcp.Tool

	Arguments []argument
}

// argument is an argument of an MCP tool.
type argument struct {
	Name        string
	Type        string
	Description string
}

// newSite returns the files of the site, by name. image holds the protos.
func newSite(image []byte) (map[string][]byte, error) {
	files, err := readImage(image)
	if err != nil {
		return nil, err
	}

	tools, err := newTools()
	if err != nil {
		return nil, err
	}

	layout, err := template.ParseFS(assets, "assets/*.html")
	if err != nil {
		return nil, fmt.Errorf("read the templates: %w", err)
	}

	result, err := newStyles()
	if err != nil {
		return nil, err
	}

	for _, entry := range pages() {
		content, err := newPage(layout, entry, files, tools)
		if err != nil {
			return nil, fmt.Errorf("page %s: %w", entry.File, err)
		}

		result[entry.File] = content
	}

	return result, nil
}

// newStyles returns the style sheets, by name.
func newStyles() (map[string][]byte, error) {
	result := map[string][]byte{}

	for _, name := range []string{"style.css", "content.css"} {
		style, err := assets.ReadFile("assets/" + name)
		if err != nil {
			return nil, fmt.Errorf("read a style sheet: %w", err)
		}

		result[name] = style
	}

	return result, nil
}

// newPage returns the HTML of a page.
func newPage(
	layout *template.Template,
	entry page,
	files *protoregistry.Files,
	tools []tool,
) ([]byte, error) {
	data := view{page: entry, Pages: pages(), Files: nil, Tools: tools}

	for _, name := range entry.Packages {
		found := readPackage(files, root+name)
		if found == nil {
			return nil, fmt.Errorf("%w: %s", errNoPackage, name)
		}

		data.Files = append(data.Files, found...)
	}

	var output bytes.Buffer

	err := layout.ExecuteTemplate(&output, entry.Template, data)
	if err != nil {
		return nil, fmt.Errorf("write the page: %w", err)
	}

	return output.Bytes(), nil
}

// pages returns the pages of the site, in the order of the menu.
//
//nolint:funlen // one entry for each page
func pages() []page {
	return []page{
		{
			File:     "index.html",
			Title:    "The APIs of the evcore OCPP engine",
			Label:    "Overview",
			Summary:  "Which API to use, who serves it and how to call it.",
			Template: overviewTemplate,
			Packages: nil,
		},
		{
			File:     "rest.html",
			Title:    "REST API",
			Label:    "REST",
			Summary:  "Every path of the REST API, from the OpenAPI document.",
			Template: restTemplate,
			Packages: nil,
		},
		{
			File:     "administration.html",
			Title:    "Administration API",
			Label:    "Administration",
			Summary:  "Manage the stations and the operators, over gRPC.",
			Template: protoTemplate,
			Packages: []protoreflect.FullName{"admin.v1"},
		},
		{
			File:  "commands.html",
			Title: "Command API",
			Label: "Commands",
			Summary: "Send an operation to a station of any OCPP version, " +
				"over gRPC.",
			Template: protoTemplate,
			Packages: []protoreflect.FullName{"command.v1"},
		},
		{
			File:  "reports.html",
			Title: "Events and Data APIs",
			Label: "Events and data",
			Summary: "Follow and read what the stations report, " +
				"over gRPC.",
			Template: protoTemplate,
			Packages: []protoreflect.FullName{"events.v1", "data.v1"},
		},
		version("ocpp16", "1.6", typesPackage),
		version("ocpp201", "2.0.1", "messages", typesPackage),
		version("ocpp21", "2.1", "messages", typesPackage),
		{
			File:     "queue.html",
			Title:    "Gateway queue",
			Label:    "Queue",
			Summary:  "The messages between the OCPP-J gateway and the core.",
			Template: queueTemplate,
			Packages: []protoreflect.FullName{"gateway.v1"},
		},
		{
			File:     "mcp.html",
			Title:    "MCP tools",
			Label:    "MCP",
			Summary:  "The tools with which an AI agent operates the engine.",
			Template: toolsTemplate,
			Packages: nil,
		},
	}
}

// version returns the page of what belongs to one OCPP version. shared are the
// packages that its Decider API and its reports share.
func version(name, number string, shared ...string) page {
	parts := slices.Concat([]string{"decider", "events", "data"}, shared)
	packages := make([]protoreflect.FullName, len(parts))

	for index, part := range parts {
		packages[index] = protoreflect.FullName(name + separator + part + ".v1")
	}

	return page{
		File:  name + ".html",
		Title: "OCPP " + number,
		Label: "OCPP " + number,
		Summary: "The Decider API of OCPP " + number +
			", and the form of its events, state and transactions.",
		Template: protoTemplate,
		Packages: packages,
	}
}

// fileOf returns the page that shows a proto package, and "" when none does.
func fileOf(name protoreflect.FullName) string {
	for _, entry := range pages() {
		if slices.Contains(entry.Packages, name) {
			return entry.File
		}
	}

	return ""
}

// newTools returns the MCP tools with their arguments.
func newTools() ([]tool, error) {
	definitions := mcp.Tools()
	result := make([]tool, len(definitions))

	for index, definition := range definitions {
		arguments, err := newArguments(definition.InputSchema)
		if err != nil {
			return nil, fmt.Errorf("tool %s: %w", definition.Name, err)
		}

		result[index] = tool{Tool: definition, Arguments: arguments}
	}

	return result, nil
}

// newArguments returns the arguments that a JSON Schema describes, by name.
func newArguments(text json.RawMessage) ([]argument, error) {
	var schema struct {
		Properties map[string]struct {
			Type        string `json:"type"`
			Description string `json:"description"`
		} `json:"properties"`
	}

	err := json.Unmarshal(text, &schema)
	if err != nil {
		return nil, fmt.Errorf("decode the schema: %w", err)
	}

	names := slices.Sorted(maps.Keys(schema.Properties))
	result := make([]argument, len(names))

	for index, name := range names {
		property := schema.Properties[name]
		result[index] = argument{
			Name:        name,
			Type:        property.Type,
			Description: property.Description,
		}
	}

	return result, nil
}

// Page returns the address of the gRPC method that the tool calls.
func (t tool) Page() string {
	name := strings.TrimPrefix(t.Method, slash+root)
	service, _, _ := strings.Cut(name, slash)
	parent := protoreflect.FullName(service).Parent()

	return fileOf(parent) + "#" + strings.ReplaceAll(name, slash, separator)
}
