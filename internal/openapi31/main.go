// Command openapi31 reads the OpenAPI 2.0 document that protoc-gen-openapiv2
// writes, and writes it as OpenAPI 3.1. "make proto" runs it.
//
// The generator of grpc-gateway for OpenAPI 3.1 is an alpha version, and it
// does not read the paths from proto/http.yaml. So this command converts the
// stable output. It also corrects what the protos cannot express:
//
//   - The operation id is the name of the MCP tool, for example "Reset".
//   - Each API has its own tag.
//   - The values are those of the spec: "OnIdle" for an enumeration, a number
//     for a decimal, and any JSON value for a CustomDataType.
//   - The document says that a request needs the API token.
//   - A field whose comment starts with "Required." is required.
package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	err := run(os.Stdin, os.Stdout)
	if err != nil {
		log.Fatalln("openapi31:", err)
	}
}

// run converts the document that input holds and writes it to output.
func run(input io.Reader, output io.Writer) error {
	text, err := io.ReadAll(input)
	if err != nil {
		return fmt.Errorf("read the document: %w", err)
	}

	result, err := convert(text)
	if err != nil {
		return err
	}

	_, err = output.Write(result)
	if err != nil {
		return fmt.Errorf("write the document: %w", err)
	}

	return nil
}
