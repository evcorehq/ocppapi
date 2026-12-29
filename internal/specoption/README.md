# specoption

```go
import "github.com/evcorehq/ocppapi/internal/specoption"
```

Only this module can import this package.

Package specoption reads the options with which the protos say what the spec
writes: spec_value of an enumeration value, and encoding of a string field.

Each OCPP version declares both options, with its own number. An option is known
only when the program links the types package that declares it, so this package
does.

## Reference

| Name | What it is |
| --- | --- |
| [`AsValue`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption#AsValue) | AsValue returns the comment of a field for which IsJSON is true without the words that say that its value is a text. |
| [`IsDecimal`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption#IsDecimal) | IsDecimal reports whether the string field holds the text of a decimal. |
| [`IsJSON`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption#IsJSON) | IsJSON reports whether the string field holds the text of a JSON value. |
| [`Text`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption#Text) | Text returns the text of an enumeration value in the JSON of the spec: the value of the spec, or the proto name of a value outside it. |
| [`Value`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption#Value) | Value returns the text of an enumeration value in the spec. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/specoption).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
