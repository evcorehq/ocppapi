# plugin

```go
import "github.com/evcorehq/ocppapi/internal/plugin"
```

Only this module can import this package.

Package plugin holds what the protoc plugins of this module share: how they read
a comment, refuse a type and write a JSON file.

## Reference

| Name | What it is |
| --- | --- |
| [`Text`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/plugin#Text) | Text returns a comment without its line breaks inside a paragraph. |
| [`Unsupported`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/plugin#Unsupported) | Unsupported returns the error of a field whose type a plugin does not know. |
| [`WriteJSON`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/plugin#WriteJSON) | WriteJSON adds a file with the value as indented JSON to the run. |
| [`ErrUnsupported`](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/plugin#ErrUnsupported) | ErrUnsupported is the error of a field type that a plugin does not know. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocppapi/internal/plugin).
This package is part of [`ocppapi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
