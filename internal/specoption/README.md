# specoption

```go
import "github.com/evcorehq/ocppapi/internal/specoption"
```

Only this module can import this package.

Package specoption reads the options with which the protos say what the spec
writes: spec_value of an enumeration value, and encoding of a string field.

Each OCPP version declares its options with its own number. An option is known
only when the program links the types package that declares it, so this package
does.

## Reference

| Name | What it is |
| --- | --- |
| [`AsValue`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption#AsValue) | AsValue returns the comment of a field without the words that say that its value is a text, for a field where IsJSON or IsDecimal is true. |
| [`IsDecimal`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption#IsDecimal) | IsDecimal reports whether the string field holds the text of a decimal. |
| [`IsJSON`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption#IsJSON) | IsJSON reports whether the string field holds the text of a JSON value. |
| [`IsOfVersion`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption#IsOfVersion) | IsOfVersion reports whether the message has the fields of a message or a datatype of the spec. |
| [`MayBeEmpty`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption#MayBeEmpty) | MayBeEmpty reports whether the list may be in the JSON without an item. |
| [`Text`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption#Text) | Text returns the text of an enumeration value in the JSON of the spec: the value of the spec, or the proto name of a value outside it. |
| [`Value`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption#Value) | Value returns the text of an enumeration value in the spec. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
