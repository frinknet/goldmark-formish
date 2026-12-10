// Command goldmark-formish converts Markdown from stdin to HTML on stdout.
// Formish blocks are delimited by !#open and !/#close markers:
//
//	!#id.class METHOD url
//	#field: label
//	!/#
//
// Use != and !/= for placeholder mode (labels become input placeholders).
package main

import (
	"io"
	"os"

	formish "github.com/frinknet/goldmark-formish"
)

func main() {
	if err := formish.RenderStdin(os.Stdin, os.Stdout); err != nil {
		io.WriteString(os.Stderr, err.Error()+"\n")
		os.Exit(1)
	}
}
