// Command apisite writes the website that documents the APIs of this module:
// the REST API, the gRPC APIs, the queue between the gateway and the core, and
// the MCP tools.
//
//	apisite IMAGE DIRECTORY
//
// IMAGE is the file that "buf build" writes. It holds the protos with their
// comments. The command writes the site into DIRECTORY. "make site" runs it.
//
// Every page comes from the protos or from a document that "make proto"
// generates, so the site cannot differ from the APIs.
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

const (
	// folderMode is the mode of a new folder.
	folderMode = 0o755
	// fileMode is the mode of a new file.
	fileMode = 0o644
	// imageArgument, folderArgument and arguments are the places of the
	// arguments and their number, with the name of the program.
	imageArgument  = 1
	folderArgument = 2
	arguments      = 3
)

// errUsage is the error of a wrong number of arguments.
var errUsage = errors.New("usage: apisite IMAGE DIRECTORY")

func main() {
	err := run(os.Args)
	if err != nil {
		log.Fatalln("apisite:", err)
	}
}

// run writes the site that the arguments ask for.
func run(args []string) error {
	if len(args) != arguments {
		return errUsage
	}

	//nolint:gosec // the caller of the command chooses the file
	image, err := os.ReadFile(args[imageArgument])
	if err != nil {
		return fmt.Errorf("read the image: %w", err)
	}

	files, err := newSite(image)
	if err != nil {
		return err
	}

	//nolint:gosec // the caller of the command chooses the folder
	err = os.MkdirAll(args[folderArgument], folderMode)
	if err != nil {
		return fmt.Errorf("make the folder: %w", err)
	}

	for name, content := range files {
		path := filepath.Join(args[folderArgument], name)

		//nolint:gosec // the files are public
		err = os.WriteFile(path, content, fileMode)
		if err != nil {
			return fmt.Errorf("write a page: %w", err)
		}
	}

	return nil
}
