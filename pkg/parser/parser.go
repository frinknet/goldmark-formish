package parser

import (
	"fmt"
	"strings"

	"github.com/frinknet/goldmark-formish/pkg/ast"
)

// Parse converts formish text into an ast.Form.
// The source should include the !# open marker and everything through the last field.
func Parse(source string) (*ast.Form, error) {
	lines := strings.Split(source, "\n")
	form := &ast.Form{}

	var pending *pendingField      // current field decl awaiting options
	var openFieldset *ast.Fieldset // currently open fieldset from --(legend)

	for i, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		if line == "" {
			continue
		}

		switch {
		case isFormOpen(line):
			f, err := parseFormOpen(line)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", i+1, err)
			}
			form.ID = f.ID
			form.Classes = f.Classes
			form.Method = f.Method
			form.Action = f.Action
			form.Placeholders = f.Placeholders
			pending = nil
			openFieldset = nil

		case isLegend(line):
			// Close any open fieldset, then open a new one.
			if openFieldset != nil {
				form.Fields = append(form.Fields, openFieldset)
				openFieldset = nil
			}
			openFieldset = &ast.Fieldset{Legend: parseLegend(line)}
			pending = nil

		case isHiddenDecl(line):
			if pending != nil {
				if err := resolvePending(form, pending, openFieldset); err != nil {
					return nil, fmt.Errorf("line %d: %w", i+1, err)
				}
			}
			h, err := parseHiddenDecl(line)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", i+1, err)
			}
			addField(form, openFieldset, h)
			pending = nil

		case isButtonDecl(line):
			if pending != nil {
				if err := resolvePending(form, pending, openFieldset); err != nil {
					return nil, fmt.Errorf("line %d: %w", i+1, err)
				}
			}
			btn, err := parseButtonDecl(line)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", i+1, err)
			}
			addField(form, openFieldset, btn)
			pending = nil

		case isFieldDecl(line):
			// Resolve any pending field before starting a new one.
			if pending != nil {
				if err := resolvePending(form, pending, openFieldset); err != nil {
					return nil, fmt.Errorf("line %d: %w", i+1, err)
				}
			}
			pf, err := parseFieldDecl(line)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", i+1, err)
			}
			pending = &pf

		case isRadioOption(line):
			opt, err := parseRadioOption(line)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", i+1, err)
			}
			if pending == nil {
				return nil, fmt.Errorf("line %d: radio option without a preceding field declaration", i+1)
			}
			pending.radioOpts = append(pending.radioOpts, opt)

		case isCheckboxOption(line):
			opt, err := parseCheckboxOption(line)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", i+1, err)
			}
			if pending == nil {
				return nil, fmt.Errorf("line %d: checkbox option without a preceding field declaration", i+1)
			}
			pending.checkboxOpts = append(pending.checkboxOpts, opt)

		case isSelectOption(line):
			opt, err := parseSelectOption(line)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", i+1, err)
			}
			if pending == nil {
				return nil, fmt.Errorf("line %d: select option without a preceding field declaration", i+1)
			}
			pending.selectOpts = append(pending.selectOpts, opt)

		case isTextInputDetails(line):
			if pending == nil {
				continue
			}
			ti := &ast.TextInput{
				ID:       pending.id,
				Label:    pending.label,
				Required: pending.required,
			}
			if err := applyTextInputDetails(ti, line); err != nil {
				return nil, fmt.Errorf("line %d: %w", i+1, err)
			}
			addField(form, openFieldset, ti)
			pending = nil

		case isTextareaBody(line):
			if pending == nil {
				continue
			}
			ta := &ast.Textarea{
				ID:          pending.id,
				Name:        pending.label,
				Placeholder: "",
				Attrs:       nil,
			}
			addField(form, openFieldset, ta)
			pending = nil

		case isSeparator(line):
			// ( -> ) / ( <- ) — navigation separators, ignored in HTML
			pending = nil

		default:
			return nil, fmt.Errorf("line %d: unrecognized formish syntax: %q", i+1, line)
		}
	}

	// Resolve any remaining pending field.
	if pending != nil {
		if err := resolvePending(form, pending, openFieldset); err != nil {
			return nil, err
		}
	}

	// Close any open fieldset at end of form.
	if openFieldset != nil {
		form.Fields = append(form.Fields, openFieldset)
	}

	if form.ID == "" {
		return nil, fmt.Errorf("formish block missing form declaration (!#id.class METHOD url)")
	}

	return form, nil
}

// addField appends f to the open fieldset, or to the form's top-level fields if none is open.
func addField(form *ast.Form, fs *ast.Fieldset, f ast.Field) {
	if fs != nil {
		fs.Fields = append(fs.Fields, f)
		return
	}
	form.Fields = append(form.Fields, f)
}

// resolvePending converts a pending field declaration into a concrete field
// based on which options were accumulated.
func resolvePending(form *ast.Form, pf *pendingField, fs *ast.Fieldset) error {
	switch {
	case len(pf.radioOpts) > 0:
		addField(form, fs, &ast.RadioGroup{
			ID:      pf.id,
			Label:   pf.label,
			Options: pf.radioOpts,
		})
	case len(pf.checkboxOpts) > 0:
		addField(form, fs, &ast.CheckboxGroup{
			ID:      pf.id,
			Label:   pf.label,
			Options: pf.checkboxOpts,
		})
	case len(pf.selectOpts) > 0:
		addField(form, fs, &ast.Select{
			ID:      pf.id,
			Label:   pf.label,
			Options: pf.selectOpts,
		})
	default:
		addField(form, fs, &ast.TextInput{
			ID:       pf.id,
			Label:    pf.label,
			Required: pf.required,
		})
	}
	return nil
}

// ---------- internal ----------

type pendingField struct {
	id           string
	label        string
	required     bool
	radioOpts    []ast.RadioOption
	checkboxOpts []ast.CheckboxOption
	selectOpts   []ast.SelectOption
}

// ---------- form open: !#id.class METHOD url or !=id.class METHOD url ----------

func isFormOpen(line string) bool {
	return strings.HasPrefix(line, "!#") || strings.HasPrefix(line, "!=")
}

func parseFormOpen(line string) (ast.Form, error) {
	prefix := "!#"
	placeholders := false
	if strings.HasPrefix(line, "!=") {
		prefix = "!="
		placeholders = true
	}
	// !#id.class1.class2 METHOD url  or  !=id.class1.class2 METHOD url
	rest := strings.TrimPrefix(line, prefix)
	parts := strings.Fields(rest)
	if len(parts) < 3 {
		return ast.Form{}, fmt.Errorf("expected '%sid.class METHOD url'", prefix)
	}

	idPart := parts[0]
	method := parts[1]
	action := parts[2]

	if method == "" {
		return ast.Form{}, fmt.Errorf("expected '%sid.class METHOD url'", prefix)
	}
	for _, c := range method {
		if c < 'A' || c > 'Z' {
			return ast.Form{}, fmt.Errorf("expected '%sid.class METHOD url'", prefix)
		}
	}
	if action == "" {
		return ast.Form{}, fmt.Errorf("expected '%sid.class METHOD url'", prefix)
	}

	// Split id and classes
	id := idPart
	var classes []string
	if dot := strings.Index(idPart, "."); dot >= 0 {
		id = idPart[:dot]
		classStr := idPart[dot+1:]
		classes = strings.Split(classStr, ".")
	}

	return ast.Form{
		ID:           id,
		Classes:      classes,
		Method:       method,
		Action:       action,
		Placeholders: placeholders,
	}, nil
}

// ---------- legend ----------

func isLegend(line string) bool {
	return strings.HasPrefix(line, "--(") && strings.HasSuffix(line, ")")
}

func parseLegend(line string) string {
	return strings.TrimSuffix(strings.TrimPrefix(line, "--("), ")")
}

// ---------- field declaration ----------

func isFieldDecl(line string) bool {
	if !strings.HasPrefix(line, "#") {
		return false
	}
	rest := strings.TrimPrefix(line, "#")
	return strings.Contains(rest, ":") || strings.Contains(rest, "=")
}

func parseFieldDecl(line string) (pendingField, error) {
	rest := strings.TrimPrefix(line, "#")

	// #id*: label  → required text input
	required := false
	if idx := strings.Index(rest, ":"); idx > 0 {
		idPart := rest[:idx]
		if strings.HasSuffix(idPart, "*") {
			required = true
			rest = strings.TrimSuffix(idPart, "*") + rest[idx:]
		}
	}

	parts := strings.SplitN(rest, ":", 2)
	if len(parts) != 2 {
		return pendingField{}, fmt.Errorf("expected '#<id>*: <label>' or '#<id>: <label>'")
	}
	return pendingField{
		id:       strings.TrimSpace(parts[0]),
		label:    strings.TrimSpace(parts[1]),
		required: required,
	}, nil
}

// ---------- hidden: #id=value ----------

func isHiddenDecl(line string) bool {
	if !strings.HasPrefix(line, "#") {
		return false
	}
	rest := strings.TrimPrefix(line, "#")
	return strings.Contains(rest, "=") && !strings.Contains(rest, ":")
}

func parseHiddenDecl(line string) (*ast.Hidden, error) {
	rest := strings.TrimPrefix(line, "#")
	parts := strings.SplitN(rest, "=", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("expected '#<id>=<value>'")
	}
	id := strings.TrimSpace(parts[0])
	return &ast.Hidden{
		ID:    id,
		Name:  id,
		Value: strings.TrimSpace(parts[1]),
	}, nil
}

// ---------- button: ([ label ])#id:type ----------

func isButtonDecl(line string) bool {
	return strings.HasPrefix(line, "([") && strings.Contains(line, "])#")
}

func parseButtonDecl(line string) (*ast.Button, error) {
	// ([ label ])#id:type
	openBracket := strings.Index(line, "[")
	closeBracket := strings.Index(line, "]")
	if openBracket < 0 || closeBracket < 0 || closeBracket < openBracket {
		return nil, fmt.Errorf("expected '([ label ])#id:type'")
	}
	label := strings.TrimSpace(line[openBracket+1 : closeBracket])
	rest := strings.TrimPrefix(line[closeBracket+1:], ")#")
	idType := strings.SplitN(rest, ":", 2)
	if len(idType) != 2 {
		return nil, fmt.Errorf("expected '#id:type'")
	}
	return &ast.Button{
		Label: label,
		ID:    strings.TrimSpace(idType[0]),
		Type:  strings.TrimSpace(idType[1]),
	}, nil
}

// ---------- radio option ----------

func isRadioOption(line string) bool {
	return strings.HasPrefix(line, "( )") || strings.HasPrefix(line, "(X)")
}

func parseRadioOption(line string) (ast.RadioOption, error) {
	checked := strings.HasPrefix(line, "(X)")
	rest := strings.TrimPrefix(strings.TrimPrefix(line, "( )"), "(X)")
	rest = strings.TrimSpace(rest)

	opt := ast.RadioOption{Checked: checked}

	if idx := strings.Index(rest, ","); idx >= 0 {
		attrStr := strings.TrimSpace(rest[idx+1:])
		rest = strings.TrimSpace(rest[:idx])
		if err := parseAttrs(attrStr, &opt.Attrs); err != nil {
			return opt, err
		}
	}

	parts := strings.SplitN(rest, ":", 2)
	if len(parts) != 2 {
		return opt, fmt.Errorf("expected 'value:label'")
	}
	opt.Value = strings.TrimSpace(parts[0])
	opt.Label = strings.TrimSpace(parts[1])
	return opt, nil
}

// ---------- checkbox option ----------

func isCheckboxOption(line string) bool {
	return strings.HasPrefix(line, "[ ]") || strings.HasPrefix(line, "[X]")
}

func parseCheckboxOption(line string) (ast.CheckboxOption, error) {
	checked := strings.HasPrefix(line, "[X]")
	rest := strings.TrimPrefix(strings.TrimPrefix(line, "[ ]"), "[X]")
	rest = strings.TrimSpace(rest)

	parts := strings.SplitN(rest, ":", 2)
	if len(parts) != 2 {
		return ast.CheckboxOption{Checked: checked}, fmt.Errorf("expected 'value:label'")
	}
	return ast.CheckboxOption{
		Value:   strings.TrimSpace(parts[0]),
		Label:   strings.TrimSpace(parts[1]),
		Checked: checked,
	}, nil
}

// ---------- select option ----------

func isSelectOption(line string) bool {
	return strings.HasPrefix(line, "- ")
}

func parseSelectOption(line string) (ast.SelectOption, error) {
	rest := strings.TrimPrefix(line, "- ")
	parts := strings.SplitN(rest, ":", 2)
	if len(parts) != 2 {
		return ast.SelectOption{}, fmt.Errorf("expected 'value:label'")
	}
	return ast.SelectOption{
		Value: strings.TrimSpace(parts[0]),
		Label: strings.TrimSpace(parts[1]),
	}, nil
}

// ---------- text input details: ____:"placeholder" attr=value ----------

func isTextInputDetails(line string) bool {
	return strings.HasPrefix(line, "____") && len(line) > 4
}

func applyTextInputDetails(ti *ast.TextInput, line string) error {
	rest := strings.TrimPrefix(line, "____")
	rest = strings.TrimSpace(rest)

	if rest == "" {
		return nil
	}

	// skip leading colon if present: ____:"placeholder"
	if strings.HasPrefix(rest, ":") {
		rest = strings.TrimSpace(strings.TrimPrefix(rest, ":"))
	}

	if strings.HasPrefix(rest, `"`) {
		end := strings.Index(rest[1:], `"`)
		if end < 0 {
			return fmt.Errorf("unterminated placeholder string")
		}
		ti.Placeholder = rest[1 : end+1]
		rest = strings.TrimSpace(rest[end+2:])
	}

	if rest != "" {
		if err := parseAttrs(rest, &ti.Attrs); err != nil {
			return err
		}
	}
	return nil
}

// ---------- textarea body: ____ ----------

func isTextareaBody(line string) bool {
	return line == "____"
}

// ---------- separator: ( -> ) / ( <- ) ----------

func isSeparator(line string) bool {
	return line == "( -> )" || line == "( <- )"
}

// ---------- attributes ----------

func parseAttrs(s string, m *map[string]string) error {
	if *m == nil {
		*m = make(map[string]string)
	}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			return fmt.Errorf("expected 'attr=value', got %q", part)
		}
		key := strings.TrimSpace(kv[0])
		val := strings.TrimSpace(kv[1])
		if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
			val = val[1 : len(val)-1]
		}
		(*m)[key] = val
	}
	return nil
}
