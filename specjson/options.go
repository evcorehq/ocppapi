package specjson

import (
	"strings"

	"github.com/evcorehq/ocppapi/internal/specoption"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const (
	// unspecified is the number of the enumeration value for "not given".
	unspecified = 0
	// stationID is the field that names the station in a request. The path
	// of a REST request has it too.
	stationID protoreflect.Name = "station_id"
	// timestamp is the full name of the message of a dateTime.
	timestamp protoreflect.FullName = "google.protobuf.Timestamp"
	// apis starts the name of each proto package of this module.
	apis = "ocppapi."
	// adminAPI is the package of the Administration API.
	adminAPI = "ocppapi.admin."
	// commandAPI is the package of the Command API.
	commandAPI = "ocppapi.command."
	// versionAPIs starts the packages with the messages of one version.
	versionAPIs = "ocppapi.ocpp"
)

// textOf returns the JSON text of an enumeration value.
func textOf(value protoreflect.EnumValueDescriptor) string {
	text, found := specoption.Value(value)
	if !found {
		return string(value.Name())
	}

	return text
}

// isSpec reports whether the package writes the message in the form of the
// spec. It leaves the Administration API, and the messages of other modules
// such as google.rpc.Status, to protojson.
func isSpec(message protoreflect.MessageDescriptor) bool {
	name := string(message.FullName())

	return strings.HasPrefix(name, apis) &&
		!strings.HasPrefix(name, adminAPI)
}

// isRequired reports whether the JSON of a message must have the field. An
// optional field of the spec has presence, and a list and an enumeration do not
// tell.
func isRequired(field protoreflect.FieldDescriptor) bool {
	message := string(field.Parent().FullName())
	ofVersion := strings.HasPrefix(message, versionAPIs) ||
		strings.HasPrefix(message, commandAPI)

	return ofVersion && field.Name() != stationID && !mayOmit(field)
}

// mayOmit reports whether a field can tell "not given" from its zero value, or
// is a list.
func mayOmit(field protoreflect.FieldDescriptor) bool {
	return field.HasPresence() || field.IsList() ||
		field.Kind() == protoreflect.EnumKind
}
