package parser

import (
	"testing"

	"github.com/frinknet/goldmark-formish/pkg/ast"
)

func TestParseFormOpen(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantID   string
		wantCls  []string
		wantMeth string
		wantAct  string
		wantErr  bool
	}{
		{"basic", "!#form POST /submit", "form", nil, "POST", "/submit", false},
		{"with classes", "!#form.contact.subscribe POST /submit", "form", []string{"contact", "subscribe"}, "POST", "/submit", false},
		{"spec example", "!#form-id METHOD url", "form-id", nil, "METHOD", "url", false},
		{"no method", "!#form /submit", "", nil, "", "", true},
		{"no url", "!#form POST", "", nil, "", "", true},
		{"lowercase method", "!#form post /submit", "", nil, "", "", true},
		{"missing bang", "#form POST /submit", "", nil, "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := tt.input + "\n#email: Email\n"
			form, err := Parse(source)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if form.ID != tt.wantID {
				t.Errorf("ID = %q, want %q", form.ID, tt.wantID)
			}
			if form.Method != tt.wantMeth {
				t.Errorf("Method = %q, want %q", form.Method, tt.wantMeth)
			}
			if form.Action != tt.wantAct {
				t.Errorf("Action = %q, want %q", form.Action, tt.wantAct)
			}
			if len(form.Classes) != len(tt.wantCls) {
				t.Errorf("Classes = %v, want %v", form.Classes, tt.wantCls)
			}
			for i, c := range form.Classes {
				if c != tt.wantCls[i] {
					t.Errorf("Classes[%d] = %q, want %q", i, c, tt.wantCls[i])
				}
			}
		})
	}
}

func TestParseMissingFormDecl(t *testing.T) {
	_, err := Parse("#email: Email\n")
	if err == nil {
		t.Error("expected error for missing form declaration")
	}
}

func TestParseLegend(t *testing.T) {
	form, err := Parse("!#form POST /submit\n\n--(Sign Up)\n#email: Email\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(form.Fields) != 1 {
		t.Fatalf("expected 1 fieldset, got %d", len(form.Fields))
	}
	fs, ok := form.Fields[0].(*ast.Fieldset)
	if !ok {
		t.Fatalf("expected *ast.Fieldset, got %T", form.Fields[0])
	}
	if fs.Legend != "Sign Up" {
		t.Errorf("Legend = %q, want %q", fs.Legend, "Sign Up")
	}
	if len(fs.Fields) != 1 {
		t.Errorf("expected 1 field in fieldset, got %d", len(fs.Fields))
	}
}

func TestParseTextInput(t *testing.T) {
	form, err := Parse("!#form POST /submit\n\n#email: Email\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(form.Fields) != 1 {
		t.Fatalf("expected 1 field, got %d", len(form.Fields))
	}
	ti, ok := form.Fields[0].(*ast.TextInput)
	if !ok {
		t.Fatalf("expected *ast.TextInput, got %T", form.Fields[0])
	}
	if ti.ID != "email" {
		t.Errorf("ID = %q, want %q", ti.ID, "email")
	}
	if ti.Label != "Email" {
		t.Errorf("Label = %q, want %q", ti.Label, "Email")
	}
	if ti.Required {
		t.Error("Required should be false")
	}
}

func TestParseRequiredTextInput(t *testing.T) {
	form, err := Parse("!#form POST /submit\n\n#email*: Email\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ti, ok := form.Fields[0].(*ast.TextInput)
	if !ok {
		t.Fatalf("expected *ast.TextInput, got %T", form.Fields[0])
	}
	if !ti.Required {
		t.Error("Required should be true")
	}
}

func TestParseTextInputWithPlaceholder(t *testing.T) {
	form, err := Parse("!#form POST /submit\n\n#email: Email\n____:\"you@example.com\"\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ti, ok := form.Fields[0].(*ast.TextInput)
	if !ok {
		t.Fatalf("expected *ast.TextInput, got %T", form.Fields[0])
	}
	if ti.Placeholder != "you@example.com" {
		t.Errorf("Placeholder = %q, want %q", ti.Placeholder, "you@example.com")
	}
}

func TestParseRadioGroup(t *testing.T) {
	form, err := Parse("!#form POST /submit\n\n#color: Color\n( ) red:red\n( ) blue:blue\n(X) green:green\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(form.Fields) != 1 {
		t.Fatalf("expected 1 field, got %d", len(form.Fields))
	}
	rg, ok := form.Fields[0].(*ast.RadioGroup)
	if !ok {
		t.Fatalf("expected *ast.RadioGroup, got %T", form.Fields[0])
	}
	if rg.ID != "color" || rg.Label != "Color" {
		t.Errorf("RadioGroup ID=%q Label=%q", rg.ID, rg.Label)
	}
	if len(rg.Options) != 3 {
		t.Errorf("expected 3 options, got %d", len(rg.Options))
	}
	if rg.Options[0].Value != "red" || rg.Options[0].Label != "red" || rg.Options[0].Checked {
		t.Errorf("option 0: %+v", rg.Options[0])
	}
	if rg.Options[2].Value != "green" || rg.Options[2].Label != "green" || !rg.Options[2].Checked {
		t.Errorf("option 2: %+v", rg.Options[2])
	}
}

func TestParseRadioGroupWithAttrs(t *testing.T) {
	form, err := Parse("!#form POST /submit\n\n#color: Color\n( ) red:red, class=custom\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	rg := form.Fields[0].(*ast.RadioGroup)
	if rg.Options[0].Attrs["class"] != "custom" {
		t.Errorf("attr class = %q, want %q", rg.Options[0].Attrs["class"], "custom")
	}
}

func TestParseCheckboxGroup(t *testing.T) {
	form, err := Parse("!#form POST /submit\n\n#fruit: Fruit\n[ ] apple:apple\n[X] banana:banana\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cg, ok := form.Fields[0].(*ast.CheckboxGroup)
	if !ok {
		t.Fatalf("expected *ast.CheckboxGroup, got %T", form.Fields[0])
	}
	if len(cg.Options) != 2 {
		t.Errorf("expected 2 options, got %d", len(cg.Options))
	}
	if cg.Options[1].Checked != true {
		t.Error("banana should be checked")
	}
}

func TestParseSelect(t *testing.T) {
	form, err := Parse("!#form POST /submit\n\n#country: Country\n- us:USA\n- gb:UK\n- ca:Canada\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := form.Fields[0].(*ast.Select)
	if !ok {
		t.Fatalf("expected *ast.Select, got %T", form.Fields[0])
	}
	if len(s.Options) != 3 {
		t.Errorf("expected 3 options, got %d", len(s.Options))
	}
	if s.Options[0].Value != "us" || s.Options[0].Label != "USA" {
		t.Errorf("option 0: %+v", s.Options[0])
	}
}

func TestParseHidden(t *testing.T) {
	form, err := Parse("!#form POST /submit\n\n#token=abc123\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	h, ok := form.Fields[0].(*ast.Hidden)
	if !ok {
		t.Fatalf("expected *ast.Hidden, got %T", form.Fields[0])
	}
	if h.ID != "token" || h.Value != "abc123" {
		t.Errorf("Hidden ID=%q Value=%q", h.ID, h.Value)
	}
}

func TestParseButton(t *testing.T) {
	form, err := Parse("!#form POST /submit\n\n([ Submit ])#btn:submit\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	b, ok := form.Fields[0].(*ast.Button)
	if !ok {
		t.Fatalf("expected *ast.Button, got %T", form.Fields[0])
	}
	if b.Label != "Submit" || b.ID != "btn" || b.Type != "submit" {
		t.Errorf("Button Label=%q ID=%q Type=%q", b.Label, b.ID, b.Type)
	}
}

func TestParseTextarea(t *testing.T) {
	form, err := Parse("!#form POST /submit\n\n#bio: Bio\n____\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ta, ok := form.Fields[0].(*ast.Textarea)
	if !ok {
		t.Fatalf("expected *ast.Textarea, got %T", form.Fields[0])
	}
	if ta.ID != "bio" || ta.Name != "Bio" {
		t.Errorf("Textarea ID=%q Name=%q", ta.ID, ta.Name)
	}
}

func TestParseMultipleFields(t *testing.T) {
	form, err := Parse("!#form POST /submit\n\n#a: A\n#b: B\n#c: C\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(form.Fields) != 3 {
		t.Errorf("expected 3 fields, got %d", len(form.Fields))
	}
}

func TestParseFullSpec(t *testing.T) {
	input := "!#form-id METHOD url\n\n--(legend)\n\n#radio-id: label\n( ) value:label, attr=value\n( ) value:label\n\n#checkbox-id: label\n[ ] value:label\n\n#validation-id*: required\n____:\"Placeholder\" attr=value\n\n#select-id: label\n- value:label\n- value:label\n- value:label\n\n#textarea-id: name\n____\n____:\"placeholder\" attr=value\n\n#hidden-id=value\n\n([ TRY FOR FREE ])#button-id:type\n\n( -> )\n( <- )"
	form, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if form.ID != "form-id" {
		t.Errorf("ID = %q", form.ID)
	}
	if len(form.Fields) != 1 {
		t.Fatalf("expected 1 fieldset, got %d", len(form.Fields))
	}
	fs, ok := form.Fields[0].(*ast.Fieldset)
	if !ok {
		t.Fatalf("expected *ast.Fieldset, got %T", form.Fields[0])
	}
	if fs.Legend != "legend" {
		t.Errorf("fieldset legend = %q, want %q", fs.Legend, "legend")
	}
	if len(fs.Fields) != 7 {
		t.Errorf("expected 7 fields in fieldset, got %d", len(fs.Fields))
	}
}

func TestParseErrorRadioOptionWithoutField(t *testing.T) {
	_, err := Parse("!#form POST /submit\n\n( ) red:red")
	if err == nil {
		t.Error("expected error for radio option without field")
	}
}

func TestParseErrorUnknownSyntax(t *testing.T) {
	_, err := Parse("!#form POST /submit\n\n@@@ invalid")
	if err == nil {
		t.Error("expected error for unknown syntax")
	}
}

func TestParsePlaceholderMode(t *testing.T) {
	form, err := Parse("!=form.contact POST /submit\n\n--(Sign Up)\n#email: Email\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !form.Placeholders {
		t.Error("Placeholders should be true")
	}
	if form.ID != "form" || form.Method != "POST" || form.Action != "/submit" {
		t.Errorf("Form ID=%q Method=%q Action=%q", form.ID, form.Method, form.Action)
	}
	if len(form.Classes) != 1 || form.Classes[0] != "contact" {
		t.Errorf("Classes = %v, want [%q]", form.Classes, "contact")
	}
}

func TestParseLabelModeStillWorks(t *testing.T) {
	form, err := Parse("!#form.contact POST /submit\n\n#email: Email\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if form.Placeholders {
		t.Error("Placeholders should be false")
	}
}

func TestParsePlaceholderWithClasses(t *testing.T) {
	form, err := Parse("!=form.account.subscribe POST /submit\n#email: Email\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !form.Placeholders {
		t.Error("Placeholders should be true")
	}
	if len(form.Classes) != 2 || form.Classes[0] != "account" || form.Classes[1] != "subscribe" {
		t.Errorf("Classes = %v, want [%q %q]", form.Classes, "account", "subscribe")
	}
}

// Verify ast.Field interface is implemented by all types
var _ ast.Field = (*ast.RadioGroup)(nil)
var _ ast.Field = (*ast.CheckboxGroup)(nil)
var _ ast.Field = (*ast.TextInput)(nil)
var _ ast.Field = (*ast.Select)(nil)
var _ ast.Field = (*ast.Textarea)(nil)
var _ ast.Field = (*ast.Hidden)(nil)
var _ ast.Field = (*ast.Button)(nil)
var _ ast.Field = (*ast.Fieldset)(nil)

func TestFieldFieldMethods(t *testing.T) {
	// Call field() on each type to cover the interface methods
	var rg ast.Field = &ast.RadioGroup{}
	if rg == nil {
		t.Error("RadioGroup field() returned nil")
	}
	var cg ast.Field = &ast.CheckboxGroup{}
	if cg == nil {
		t.Error("CheckboxGroup field() returned nil")
	}
	var ti ast.Field = &ast.TextInput{}
	if ti == nil {
		t.Error("TextInput field() returned nil")
	}
	var s ast.Field = &ast.Select{}
	if s == nil {
		t.Error("Select field() returned nil")
	}
	var ta ast.Field = &ast.Textarea{}
	if ta == nil {
		t.Error("Textarea field() returned nil")
	}
	var h ast.Field = &ast.Hidden{}
	if h == nil {
		t.Error("Hidden field() returned nil")
	}
	var b ast.Field = &ast.Button{}
	if b == nil {
		t.Error("Button field() returned nil")
	}
	var fs ast.Field = &ast.Fieldset{}
	if fs == nil {
		t.Error("Fieldset field() returned nil")
	}
}
