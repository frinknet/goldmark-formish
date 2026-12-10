package extender

import (
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	gparser "github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	formishparser "github.com/frinknet/goldmark-formish/pkg/parser"
	formishrenderer "github.com/frinknet/goldmark-formish/pkg/renderer"
)

// kindFormish is the goldmark node kind for formish blocks.
var kindFormish = ast.NewNodeKind("Formish")

// formishBlock is a custom goldmark block node representing a formish block.
type formishBlock struct {
	ast.BaseBlock
	HTML string
}

func (n *formishBlock) Kind() ast.NodeKind {
	return kindFormish
}

func (n *formishBlock) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

// Extender implements goldmark.Extender.
type Extender struct{}

func (e *Extender) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(gparser.WithASTTransformers(
		util.Prioritized(&formishTransformer{}, 100),
	))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(&formishRenderer{}, 100),
	))
}

// ---------- AST transformer ----------

type formishTransformer struct{}

func (t *formishTransformer) Transform(doc *ast.Document, reader text.Reader, pc gparser.Context) {
	source := reader.Source()

	type replacement struct {
		nodes []ast.Node
		html  string
	}
	var replacements []replacement

	var currentRegion []ast.Node
	inRegion := false

	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		para, ok := n.(*ast.Paragraph)
		if !ok {
			return ast.WalkContinue, nil
		}

		text := strings.TrimSpace(string(para.Text(source)))

		if !inRegion {
			if isFormOpen(text) {
				inRegion = true
				currentRegion = []ast.Node{para}
			}
			return ast.WalkContinue, nil
		}

		currentRegion = append(currentRegion, para)
		if text == "!/#" {
			// Build formish source from paragraphs between open and close
			var sb strings.Builder
			for i, p := range currentRegion {
				if i == len(currentRegion)-1 {
					continue // skip close marker
				}
				if sb.Len() > 0 {
					sb.WriteString("\n")
				}
				sb.WriteString(strings.TrimSpace(string(p.Text(source))))
			}

			form, perr := formishparser.Parse(sb.String())
			html := ""
			if perr != nil {
				html = errorCard(perr)
			} else if h, rerr := formishrenderer.Render(form); rerr != nil {
				html = errorCard(rerr)
			} else {
				html = h
			}

			replacements = append(replacements, replacement{
				nodes: currentRegion,
				html:  html,
			})
			inRegion = false
			currentRegion = nil
		}

		return ast.WalkContinue, nil
	})

	// Apply replacements
	for _, rep := range replacements {
		if len(rep.nodes) == 0 {
			continue
		}
		first := rep.nodes[0]
		parent := first.Parent()
		if parent == nil {
			continue
		}
		fb := &formishBlock{HTML: rep.html}
		parent.ReplaceChild(parent, first, fb)
		for i := 1; i < len(rep.nodes); i++ {
			parent.RemoveChild(parent, rep.nodes[i])
		}
	}
}

// isFormOpen checks if text is a form open marker: !#id.class METHOD url
func isFormOpen(text string) bool {
	if !strings.HasPrefix(text, "!#") {
		return false
	}
	rest := strings.TrimPrefix(text, "!#")
	parts := strings.Fields(rest)
	if len(parts) < 3 {
		return false
	}
	idPart := parts[0]
	if idPart == "" {
		return false
	}
	method := parts[1]
	if method == "" {
		return false
	}
	for _, c := range method {
		if c < 'A' || c > 'Z' {
			return false
		}
	}
	return parts[2] != ""
}

// ---------- node renderer ----------

type formishRenderer struct{}

func (r *formishRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindFormish, r.Render)
}

func (r *formishRenderer) Render(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	fb := n.(*formishBlock)
	_, err := w.Write([]byte(fb.HTML))
	return ast.WalkContinue, err
}

// ---------- error card ----------

// ErrorCard renders a parse/render error as an HTML error card.
func ErrorCard(err error) string {
	return `<div class="formish-error">formish: ` + escapeHTML(err.Error()) + `</div>`
}

func errorCard(err error) string {
	return ErrorCard(err)
}

func escapeHTML(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '<':
			sb.WriteString("&lt;")
		case '>':
			sb.WriteString("&gt;")
		case '&':
			sb.WriteString("&amp;")
		case '"':
			sb.WriteString("&quot;")
		case '\'':
			sb.WriteString("&#39;")
		default:
			sb.WriteByte(s[i])
		}
	}
	return sb.String()
}
