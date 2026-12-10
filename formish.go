package formish

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/yuin/goldmark"

	"github.com/frinknet/goldmark-formish/pkg/extender"
	"github.com/frinknet/goldmark-formish/pkg/parser"
	"github.com/frinknet/goldmark-formish/pkg/renderer"
)

// New returns a Goldmark processor configured with the formish extension.
func New() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(&extender.Extender{}),
	)
}

// Render converts Markdown containing formish blocks to HTML.
// Formish blocks are delimited by !#open and !/#close markers:
//
//	!#id.class METHOD url
//	#field: label
//	!/#
//
// Use != and !/= for placeholder mode (labels become input placeholders):
//
//	!=id.class METHOD url
//	#field: label
//
// !/=
//
// Regular markdown can appear before, after, or between formish blocks.
func Render(source []byte) ([]byte, error) {
	segments, err := splitFormish(string(source))
	if err != nil {
		return nil, err
	}

	md := New()
	var buf bytes.Buffer

	for _, seg := range segments {
		if seg.isFormish {
			form, perr := parser.Parse(seg.content)
			if perr != nil {
				buf.Write([]byte(extender.ErrorCard(perr)))
				continue
			}
			html, rerr := renderer.Render(form)
			if rerr != nil {
				buf.Write([]byte(extender.ErrorCard(rerr)))
				continue
			}
			buf.Write([]byte(html))
		} else {
			if err := md.Convert([]byte(seg.content), &buf); err != nil {
				return nil, err
			}
		}
	}

	return buf.Bytes(), nil
}

// RenderStdin reads Markdown from r and writes rendered HTML to w.
// It is the stdin-to-stdout entry point used by the container.
func RenderStdin(r io.Reader, w io.Writer) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	out, err := Render(data)
	if err != nil {
		return err
	}
	_, err = w.Write(out)
	return err
}

// segment is a piece of the source, either formish or regular markdown.
type segment struct {
	isFormish    bool
	placeholders bool
	content      string
}

// splitFormish splits source into alternating formish and non-formish segments.
// Formish regions are delimited by !#open/!/#close or !=open!/=close markers.
func splitFormish(source string) ([]segment, error) {
	lines := strings.Split(source, "\n")
	var segments []segment
	var current strings.Builder
	inFormish := false
	placeholders := false

	for _, line := range lines {
		if !inFormish {
			if isFormOpen(line) {
				// Flush accumulated non-formish content
				if current.Len() > 0 {
					segments = append(segments, segment{isFormish: false, content: current.String()})
					current.Reset()
				}
				inFormish = true
				placeholders = strings.HasPrefix(line, "!=")
				current.WriteString(line)
				current.WriteString("\n")
			} else {
				current.WriteString(line)
				current.WriteString("\n")
			}
		} else {
			if isFormClose(line, placeholders) {
				segments = append(segments, segment{isFormish: true, placeholders: placeholders, content: current.String()})
				current.Reset()
				inFormish = false
				placeholders = false
			} else {
				current.WriteString(line)
				current.WriteString("\n")
			}
		}
	}

	// Flush remaining content
	if current.Len() > 0 {
		if inFormish {
			if placeholders {
				return nil, fmt.Errorf("unclosed formish block: missing !/=")
			}
			return nil, fmt.Errorf("unclosed formish block: missing !/#")
		}
		segments = append(segments, segment{isFormish: false, content: current.String()})
	}

	return segments, nil
}

// isFormOpen checks if a line is a form open marker: !#id.class METHOD url or !=id.class METHOD url
func isFormOpen(line string) bool {
	return strings.HasPrefix(line, "!#") || strings.HasPrefix(line, "!=")
}

// isFormClose checks if a line is the matching close marker for a formish block.
func isFormClose(line string, placeholders bool) bool {
	if placeholders {
		return line == "!/="
	}
	return line == "!/#"
}
