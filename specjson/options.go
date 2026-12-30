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
	// versionAPIs starts the packages with the messages of one version.
	versionAPIs = "ocppapi.ocpp"
	// requestSuffix ends the name of a request.
	requestSuffix = "Request"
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
	return specoption.IsOfVersion(field.ContainingMessage()) &&
		field.Name() != stationID && !mayOmit(field)
}

// mayOmit reports whether a field can tell "not given" from its zero value, or
// is a list.
func mayOmit(field protoreflect.FieldDescriptor) bool {
	return field.HasPresence() || field.IsList() ||
		field.Kind() == protoreflect.EnumKind
}

// isCall reports whether the message is a request of a caller of the Command
// API, the Data API or the Events API. The requests in the packages of an OCPP
// version come from a station.
func isCall(message protoreflect.MessageDescriptor) bool {
	name := string(message.FullName())

	return !strings.HasPrefix(name, versionAPIs) &&
		strings.HasSuffix(name, requestSuffix)
}
