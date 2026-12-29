package specjson

import (
	"strings"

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
	return isOfVersion(field.ContainingMessage()) &&
		field.Name() != stationID && !mayOmit(field)
}

// isOfVersion reports whether the message has the fields of a message or a
// datatype of the spec. The events and the pages of the Data API do not.
func isOfVersion(message protoreflect.MessageDescriptor) bool {
	name := string(message.FullName())

	return strings.HasPrefix(name, versionAPIs) ||
		strings.HasPrefix(name, commandAPI)
}

// mayOmit reports whether a field can tell "not given" from its zero value, or
// is a list.
func mayOmit(field protoreflect.FieldDescriptor) bool {
	return field.HasPresence() || field.IsList() ||
		field.Kind() == protoreflect.EnumKind
}

// mayBeEmpty reports whether the list may be there without an item. The spec
// allows no empty field (OCPP-J 2.1, section 4.1.5), and an empty list can mean
// more than its caller wants: ClearTariffs without ids clears every tariff
// (I10.FR.01). The lists of GetConfiguration may be empty (OCPP 1.6, section
// 5.8), and so may those that are not of the spec.
func mayBeEmpty(list protoreflect.FieldDescriptor) bool {
	message := list.ContainingMessage()

	return !isOfVersion(message) ||
		strings.HasPrefix(string(message.Name()), "GetConfiguration")
}
