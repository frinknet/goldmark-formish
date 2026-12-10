package renderer

import (
	"fmt"
	"html"
	"strings"

	"github.com/frinknet/goldmark-formish/pkg/ast"
)

// Render converts an ast.Form into an HTML string.
func Render(f *ast.Form) (string, error) {
	var sb strings.Builder
	classAttr := ""
	if len(f.Classes) > 0 {
		classAttr = ` class="` + html.EscapeString(strings.Join(f.Classes, " ")) + `"`
	}
	sb.WriteString(fmt.Sprintf(`<form id="%s"%s method="%s" action="%s">`,
		html.EscapeString(f.ID), classAttr, html.EscapeString(f.Method), html.EscapeString(f.Action)))
	sb.WriteString("\n")

	placeholders := f.Placeholders
	for _, field := range f.Fields {
		if err := renderField(&sb, field, placeholders); err != nil {
			return "", err
		}
	}

	sb.WriteString("</form>")
	return sb.String(), nil
}

func renderField(sb *strings.Builder, field ast.Field, placeholders bool) error {
	switch f := field.(type) {
	case *ast.Fieldset:
		return renderFieldset(sb, f, placeholders)
	case *ast.RadioGroup:
		return renderRadioGroup(sb, f, placeholders)
	case *ast.CheckboxGroup:
		return renderCheckboxGroup(sb, f, placeholders)
	case *ast.TextInput:
		return renderTextInput(sb, f, placeholders)
	case *ast.Select:
		return renderSelect(sb, f, placeholders)
	case *ast.Textarea:
		return renderTextarea(sb, f, placeholders)
	case *ast.Hidden:
		return renderHidden(sb, f)
	case *ast.Button:
		return renderButton(sb, f)
	default:
		return fmt.Errorf("unknown field type: %T", field)
	}
}

func attrsString(m map[string]string) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sortStrings(keys)
	var sb strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&sb, ` %s="%s"`, html.EscapeString(k), html.EscapeString(m[k]))
	}
	return sb.String()
}

// sortStrings is a small inline sort to avoid importing sort for a single use.
func sortStrings(s []string) {
	for i := 0; i < len(s); i++ {
		for j := i + 1; j < len(s); j++ {
			if s[j] < s[i] {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
}

// ---------- radio group ----------

func renderRadioGroup(sb *strings.Builder, rg *ast.RadioGroup, placeholders bool) error {
	sb.WriteString(`  <fieldset>`)
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf(`    <legend>%s</legend>`, html.EscapeString(rg.Label)))
	sb.WriteString("\n")
	for _, opt := range rg.Options {
		checked := ""
		if opt.Checked {
			checked = ` checked`
		}
		sb.WriteString(fmt.Sprintf(`    <label><input type="radio" name="%s" value="%s"%s%s> %s</label>`,
			html.EscapeString(rg.ID),
			html.EscapeString(opt.Value),
			checked,
			attrsString(opt.Attrs),
			html.EscapeString(opt.Label),
		))
		sb.WriteString("\n")
	}
	sb.WriteString(`  </fieldset>`)
	sb.WriteString("\n")
	return nil
}

// ---------- checkbox group ----------

func renderCheckboxGroup(sb *strings.Builder, cg *ast.CheckboxGroup, placeholders bool) error {
	sb.WriteString(`  <fieldset>`)
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf(`    <legend>%s</legend>`, html.EscapeString(cg.Label)))
	sb.WriteString("\n")
	for _, opt := range cg.Options {
		checked := ""
		if opt.Checked {
			checked = ` checked`
		}
		sb.WriteString(fmt.Sprintf(`    <label><input type="checkbox" name="%s" value="%s"%s> %s</label>`,
			html.EscapeString(cg.ID),
			html.EscapeString(opt.Value),
			checked,
			html.EscapeString(opt.Label),
		))
		sb.WriteString("\n")
	}
	sb.WriteString(`  </fieldset>`)
	sb.WriteString("\n")
	return nil
}

// ---------- fieldset ----------

func renderFieldset(sb *strings.Builder, fs *ast.Fieldset, placeholders bool) error {
	sb.WriteString(`  <fieldset>`)
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf(`    <legend>%s</legend>`, html.EscapeString(fs.Legend)))
	sb.WriteString("\n")
	for _, field := range fs.Fields {
		if err := renderField(sb, field, placeholders); err != nil {
			return err
		}
	}
	sb.WriteString(`  </fieldset>`)
	sb.WriteString("\n")
	return nil
}

// ---------- text input ----------

func renderTextInput(sb *strings.Builder, ti *ast.TextInput, placeholders bool) error {
	required := ""
	if ti.Required {
		required = ` required`
	}
	if placeholders {
		ph := ti.Label
		if ti.Placeholder != "" {
			ph = ti.Placeholder
		}
		sb.WriteString(fmt.Sprintf(`  <input type="text" id="%s" name="%s"%s%s%s>`,
			html.EscapeString(ti.ID),
			html.EscapeString(ti.ID),
			placeholderAttr(ph),
			required,
			attrsString(ti.Attrs),
		))
		sb.WriteString("\n")
		return nil
	}
	sb.WriteString(fmt.Sprintf(`  <label for="%s">%s</label>`,
		html.EscapeString(ti.ID), html.EscapeString(ti.Label)))
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf(`  <input type="text" id="%s" name="%s"%s%s%s>`,
		html.EscapeString(ti.ID),
		html.EscapeString(ti.ID),
		placeholderAttr(ti.Placeholder),
		required,
		attrsString(ti.Attrs),
	))
	sb.WriteString("\n")
	return nil
}

func placeholderAttr(p string) string {
	if p == "" {
		return ""
	}
	return ` placeholder="` + html.EscapeString(p) + `"`
}

// ---------- select ----------

func renderSelect(sb *strings.Builder, s *ast.Select, placeholders bool) error {
	if placeholders {
		sb.WriteString(fmt.Sprintf(`  <select id="%s" name="%s"%s>`,
			html.EscapeString(s.ID), html.EscapeString(s.ID), placeholderAttr(s.Label)))
		sb.WriteString("\n")
		for _, opt := range s.Options {
			selected := ""
			if opt.Selected {
				selected = ` selected`
			}
			sb.WriteString(fmt.Sprintf(`    <option value="%s"%s>%s</option>`,
				html.EscapeString(opt.Value), selected, html.EscapeString(opt.Label)))
			sb.WriteString("\n")
		}
		sb.WriteString(`  </select>`)
		sb.WriteString("\n")
		return nil
	}
	sb.WriteString(fmt.Sprintf(`  <label for="%s">%s</label>`,
		html.EscapeString(s.ID), html.EscapeString(s.Label)))
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf(`  <select id="%s" name="%s">`,
		html.EscapeString(s.ID), html.EscapeString(s.ID)))
	sb.WriteString("\n")
	for _, opt := range s.Options {
		selected := ""
		if opt.Selected {
			selected = ` selected`
		}
		sb.WriteString(fmt.Sprintf(`    <option value="%s"%s>%s</option>`,
			html.EscapeString(opt.Value), selected, html.EscapeString(opt.Label)))
		sb.WriteString("\n")
	}
	sb.WriteString(`  </select>`)
	sb.WriteString("\n")
	return nil
}

// ---------- textarea ----------

func renderTextarea(sb *strings.Builder, ta *ast.Textarea, placeholders bool) error {
	if placeholders {
		sb.WriteString(fmt.Sprintf(`  <textarea id="%s" name="%s"%s%s>`,
			html.EscapeString(ta.ID),
			html.EscapeString(ta.Name),
			placeholderAttr(ta.Name),
			attrsString(ta.Attrs),
		))
		sb.WriteString("\n  </textarea>")
		sb.WriteString("\n")
		return nil
	}
	sb.WriteString(fmt.Sprintf(`  <label for="%s">%s</label>`,
		html.EscapeString(ta.ID), html.EscapeString(ta.Name)))
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf(`  <textarea id="%s" name="%s"%s%s>`,
		html.EscapeString(ta.ID),
		html.EscapeString(ta.Name),
		placeholderAttr(ta.Placeholder),
		attrsString(ta.Attrs),
	))
	sb.WriteString("\n  </textarea>")
	sb.WriteString("\n")
	return nil
}

// ---------- hidden ----------

func renderHidden(sb *strings.Builder, h *ast.Hidden) error {
	sb.WriteString(fmt.Sprintf(`  <input type="hidden" id="%s" name="%s" value="%s">`,
		html.EscapeString(h.ID), html.EscapeString(h.Name), html.EscapeString(h.Value)))
	sb.WriteString("\n")
	return nil
}

// ---------- button ----------

func renderButton(sb *strings.Builder, b *ast.Button) error {
	sb.WriteString(fmt.Sprintf(`  <button type="%s" id="%s" name="%s">%s</button>`,
		html.EscapeString(b.Type),
		html.EscapeString(b.ID),
		html.EscapeString(b.ID),
		html.EscapeString(b.Label),
	))
	sb.WriteString("\n")
	return nil
}
