package main

import (
	"fmt"
	"go/doc/comment"
	"html/template"
	"slices"
	"strings"

	"github.com/evcorehq/ocppapi/internal/specoption"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

// root starts the name of every proto package of this module.
const root = "ocppapi."

// newline ends a line of a comment.
const newline = "\n"

// protoFile is a proto file, as a page shows it.
type protoFile struct {
	Package  string
	Source   string
	Comment  template.HTML
	Services []service
	Messages []message
	Enums    []enum
}

// service is a gRPC service.
type service struct {
	Name    string
	ID      string
	Comment template.HTML
	Methods []method
}

// method is an RPC of a service.
type method struct {
	Name     string
	ID       string
	Request  typeLink
	Response typeLink
	Stream   bool
	Comment  template.HTML
}

// message is a message with its fields.
type message struct {
	Name    string
	ID      string
	Comment template.HTML
	Fields  []field
}

// field is a field of a message.
type field struct {
	Name     string
	Number   protoreflect.FieldNumber
	Type     typeLink
	Repeated bool
	// Choice is the name of the oneof of the field, if it has one.
	Choice  string
	Comment template.HTML
}

// enum is an enumeration with its values.
type enum struct {
	Name    string
	ID      string
	Comment template.HTML
	Values  []enumValue
}

// enumValue is a value of an enumeration.
type enumValue struct {
	Name string
	// Spec is the value in the spec and in JSON. It is empty for UNSPECIFIED,
	// and outside the spec.
	Spec    string
	Number  protoreflect.EnumNumber
	Comment template.HTML
}

// typeLink is the name of a type, and its address. Address is empty for a type
// of another module.
type typeLink struct {
	Name    string
	Address string
}

// readImage returns the protos of an image of buf.
func readImage(image []byte) (*protoregistry.Files, error) {
	set := new(descriptorpb.FileDescriptorSet)

	err := proto.Unmarshal(image, set)
	if err != nil {
		return nil, fmt.Errorf("decode the image: %w", err)
	}

	files, err := protodesc.NewFiles(set)
	if err != nil {
		return nil, fmt.Errorf("link the protos: %w", err)
	}

	return files, nil
}

// readPackage returns the proto files of a package, in the order of their
// paths, so that each build writes the same page.
func readPackage(
	files *protoregistry.Files, name protoreflect.FullName,
) []protoFile {
	var result []protoFile

	files.RangeFilesByPackage(
		name, func(file protoreflect.FileDescriptor) bool {
			result = append(result, newFile(file))

			return true
		},
	)

	slices.SortFunc(result, func(first, second protoFile) int {
		return strings.Compare(first.Source, second.Source)
	})

	return result
}

// newFile returns a proto file.
func newFile(file protoreflect.FileDescriptor) protoFile {
	result := protoFile{
		Package:  string(file.Package()),
		Source:   file.Path(),
		Comment:  "",
		Services: list(file.Services(), newService),
		Messages: list(file.Messages(), newMessage),
		Enums:    list(file.Enums(), newEnum),
	}

	// The introduction of a file without a service stands before its first
	// message, apart from the comment of that one.
	if result.Services == nil && result.Messages != nil {
		result.Comment = introduction(file)
	}

	return result
}

// introduction returns the comments that stand apart before the first message.
func introduction(file protoreflect.FileDescriptor) template.HTML {
	const first = 0

	location := file.SourceLocations().ByDescriptor(file.Messages().Get(first))

	return render(strings.Join(location.LeadingDetachedComments, newline))
}

// newService returns a service.
func newService(source protoreflect.ServiceDescriptor) service {
	return service{
		Name:    string(source.Name()),
		ID:      anchor(source),
		Comment: commentOf(source),
		Methods: list(source.Methods(), newMethod),
	}
}

// newMethod returns an RPC.
func newMethod(source protoreflect.MethodDescriptor) method {
	return method{
		Name:     string(source.Name()),
		ID:       anchor(source),
		Request:  link(source.Input()),
		Response: link(source.Output()),
		Stream:   source.IsStreamingServer(),
		Comment:  commentOf(source),
	}
}

// newMessage returns a message.
func newMessage(source protoreflect.MessageDescriptor) message {
	return message{
		Name:    string(source.Name()),
		ID:      anchor(source),
		Comment: commentOf(source),
		Fields:  list(source.Fields(), newField),
	}
}

// newField returns a field.
func newField(source protoreflect.FieldDescriptor) field {
	result := field{
		Name:     string(source.Name()),
		Number:   source.Number(),
		Type:     typeLink{Name: source.Kind().String(), Address: ""},
		Repeated: source.IsList(),
		Choice:   "",
		Comment:  commentOf(source),
	}

	if source.Message() != nil {
		result.Type = link(source.Message())
	}

	if source.Enum() != nil {
		result.Type = link(source.Enum())
	}

	choice := source.ContainingOneof()
	if choice != nil && !choice.IsSynthetic() {
		result.Choice = string(choice.Name())
	}

	return result
}

// newEnum returns an enumeration.
func newEnum(source protoreflect.EnumDescriptor) enum {
	return enum{
		Name:    string(source.Name()),
		ID:      anchor(source),
		Comment: commentOf(source),
		Values:  list(source.Values(), newEnumValue),
	}
}

// newEnumValue returns a value of an enumeration.
func newEnumValue(source protoreflect.EnumValueDescriptor) enumValue {
	spec, _ := specoption.Value(source)

	return enumValue{
		Name:    string(source.Name()),
		Spec:    spec,
		Number:  source.Number(),
		Comment: commentOf(source),
	}
}

// list returns the elements of a list of descriptors, each one converted. An
// empty list is nil.
func list[S, T any](
	source interface {
		Len() int
		Get(index int) S
	},
	convert func(S) T,
) []T {
	const empty = 0
	if source.Len() == empty {
		return nil
	}

	result := make([]T, source.Len())
	for index := range result {
		result[index] = convert(source.Get(index))
	}

	return result
}

// anchor returns the id of an element on its page: its full name without the
// root.
func anchor(source protoreflect.Descriptor) string {
	return strings.TrimPrefix(string(source.FullName()), root)
}

// link returns a link to a type.
func link(source protoreflect.Descriptor) typeLink {
	if !strings.HasPrefix(string(source.FullName()), root) {
		return typeLink{Name: string(source.FullName()), Address: ""}
	}

	id := anchor(source)
	parent := strings.TrimPrefix(string(source.ParentFile().Package()), root)

	return typeLink{
		Name:    string(source.Name()),
		Address: fileOf(protoreflect.FullName(parent)) + "#" + id,
	}
}

// commentOf returns the comment before an element.
func commentOf(source protoreflect.Descriptor) template.HTML {
	return render(source.ParentFile().SourceLocations().
		ByDescriptor(source).LeadingComments)
}

// render returns a comment as HTML. The protos write their comments as Go
// does, with lists and code blocks.
func render(text string) template.HTML {
	var (
		parser  comment.Parser
		printer comment.Printer
	)

	//nolint:gosec // the printer escapes the text
	return template.HTML(printer.HTML(parser.Parse(unindent(text))))
}

// unindent removes the space that follows "//" on each line.
func unindent(text string) string {
	lines := strings.Split(text, newline)
	for index, line := range lines {
		lines[index] = strings.TrimPrefix(line, " ")
	}

	return strings.Join(lines, newline)
}
