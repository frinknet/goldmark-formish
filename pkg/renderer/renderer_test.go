package renderer

import (
	"strings"
	"testing"

	"github.com/frinknet/goldmark-formish/pkg/ast"
)

func TestRenderTextInput(t *testing.T) {
	ti := &ast.TextInput{
		ID:          "email",
		Label:       "Email",
		Placeholder: "you@example.com",
		Required:    true,
		Attrs:       map[string]string{"class": "form-control"},
	}
	out, err := Render(&ast.Form{ID: "f", Method: "POST", Action: "/x", Fields: []ast.Field{ti}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<input type="text" id="email" name="email" placeholder="you@example.com" required class="form-control">`) {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestRenderRadioGroup(t *testing.T) {
	rg := &ast.RadioGroup{
		ID:    "color",
		Label: "Color",
		Options: []ast.RadioOption{
			{Value: "red", Label: "Red"},
			{Value: "blue", Label: "Blue", Checked: true},
		},
	}
	out, err := Render(&ast.Form{ID: "f", Method: "POST", Action: "/x", Fields: []ast.Field{rg}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<fieldset>`) {
		t.Errorf("missing fieldset:\n%s", out)
	}
	if !strings.Contains(out, `<input type="radio" name="color" value="blue" checked>`) {
		t.Errorf("missing checked radio:\n%s", out)
	}
}

func TestRenderCheckboxGroup(t *testing.T) {
	cg := &ast.CheckboxGroup{
		ID:    "fruit",
		Label: "Fruit",
		Options: []ast.CheckboxOption{
			{Value: "apple", Label: "Apple"},
			{Value: "banana", Label: "Banana", Checked: true},
		},
	}
	out, err := Render(&ast.Form{ID: "f", Method: "POST", Action: "/x", Fields: []ast.Field{cg}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<input type="checkbox" name="fruit" value="banana" checked>`) {
		t.Errorf("missing checked checkbox:\n%s", out)
	}
}

func TestRenderSelect(t *testing.T) {
	s := &ast.Select{
		ID:    "country",
		Label: "Country",
		Options: []ast.SelectOption{
			{Value: "us", Label: "USA"},
			{Value: "gb", Label: "UK", Selected: true},
		},
	}
	out, err := Render(&ast.Form{ID: "f", Method: "POST", Action: "/x", Fields: []ast.Field{s}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<option value="gb" selected>UK</option>`) {
		t.Errorf("missing selected option:\n%s", out)
	}
}

func TestRenderTextarea(t *testing.T) {
	ta := &ast.Textarea{
		ID:          "bio",
		Name:        "Bio",
		Placeholder: "Tell us about yourself",
	}
	out, err := Render(&ast.Form{ID: "f", Method: "POST", Action: "/x", Fields: []ast.Field{ta}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<textarea id="bio" name="Bio" placeholder="Tell us about yourself">`) {
		t.Errorf("missing textarea:\n%s", out)
	}
	if !strings.Contains(out, `</textarea>`) {
		t.Errorf("missing closing textarea:\n%s", out)
	}
}

func TestRenderHidden(t *testing.T) {
	h := &ast.Hidden{ID: "token", Name: "token", Value: "abc123"}
	out, err := Render(&ast.Form{ID: "f", Method: "POST", Action: "/x", Fields: []ast.Field{h}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<input type="hidden" id="token" name="token" value="abc123">`) {
		t.Errorf("missing hidden input:\n%s", out)
	}
}

func TestRenderButton(t *testing.T) {
	b := &ast.Button{Label: "Submit", ID: "btn", Type: "submit"}
	out, err := Render(&ast.Form{ID: "f", Method: "POST", Action: "/x", Fields: []ast.Field{b}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<button type="submit" id="btn" name="btn">Submit</button>`) {
		t.Errorf("missing button:\n%s", out)
	}
}

func TestRenderLegend(t *testing.T) {
	fs := &ast.Fieldset{
		Legend: "Sign Up",
		Fields: []ast.Field{
			&ast.TextInput{ID: "email", Label: "Email"},
		},
	}
	out, err := Render(&ast.Form{ID: "f", Method: "POST", Action: "/x", Fields: []ast.Field{fs}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<fieldset>`) {
		t.Errorf("missing fieldset:\n%s", out)
	}
	if !strings.Contains(out, `<legend>Sign Up</legend>`) {
		t.Errorf("missing legend:\n%s", out)
	}
	if !strings.Contains(out, `<label for="email">Email</label>`) {
		t.Errorf("missing field inside fieldset:\n%s", out)
	}
	if !strings.Contains(out, `</fieldset>`) {
		t.Errorf("missing closing fieldset:\n%s", out)
	}
}

func TestRenderFieldsetNested(t *testing.T) {
	fs := &ast.Fieldset{
		Legend: "Account",
		Fields: []ast.Field{
			&ast.TextInput{ID: "name", Label: "Name"},
			&ast.TextInput{ID: "email", Label: "Email"},
		},
	}
	out, err := Render(&ast.Form{ID: "f", Method: "POST", Action: "/x", Fields: []ast.Field{fs}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<fieldset>`) {
		t.Errorf("missing fieldset:\n%s", out)
	}
	if !strings.Contains(out, `<legend>Account</legend>`) {
		t.Errorf("missing legend:\n%s", out)
	}
	if strings.Count(out, `<label for="`) != 2 {
		t.Errorf("expected 2 labels, got:\n%s", out)
	}
}

func TestRenderPlaceholderTextInput(t *testing.T) {
	form := &ast.Form{
		ID:           "f",
		Method:       "POST",
		Action:       "/x",
		Placeholders: true,
		Fields: []ast.Field{
			&ast.TextInput{ID: "email", Label: "Email"},
		},
	}
	out, err := Render(form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<input type="text" id="email" name="email" placeholder="Email">`) {
		t.Errorf("missing placeholder input:\n%s", out)
	}
	if strings.Contains(out, `<label for="email">`) {
		t.Errorf("unexpected label in placeholder mode:\n%s", out)
	}
}

func TestRenderPlaceholderTextInputWithExplicitPlaceholder(t *testing.T) {
	form := &ast.Form{
		ID:           "f",
		Method:       "POST",
		Action:       "/x",
		Placeholders: true,
		Fields: []ast.Field{
			&ast.TextInput{ID: "email", Label: "Email", Placeholder: "you@example.com"},
		},
	}
	out, err := Render(form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `placeholder="you@example.com"`) {
		t.Errorf("missing explicit placeholder:\n%s", out)
	}
	if !strings.Contains(out, `<input type="text" id="email" name="email" placeholder="you@example.com">`) {
		t.Errorf("missing placeholder input:\n%s", out)
	}
}

func TestRenderPlaceholderSelect(t *testing.T) {
	form := &ast.Form{
		ID:           "f",
		Method:       "POST",
		Action:       "/x",
		Placeholders: true,
		Fields: []ast.Field{
			&ast.Select{ID: "country", Label: "Country"},
		},
	}
	out, err := Render(form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<select id="country" name="country" placeholder="Country">`) {
		t.Errorf("missing placeholder select:\n%s", out)
	}
	if strings.Contains(out, `<label for="country">`) {
		t.Errorf("unexpected label in placeholder mode:\n%s", out)
	}
}

func TestRenderPlaceholderTextarea(t *testing.T) {
	form := &ast.Form{
		ID:           "f",
		Method:       "POST",
		Action:       "/x",
		Placeholders: true,
		Fields: []ast.Field{
			&ast.Textarea{ID: "bio", Name: "Bio"},
		},
	}
	out, err := Render(form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<textarea id="bio" name="Bio" placeholder="Bio">`) {
		t.Errorf("missing placeholder textarea:\n%s", out)
	}
}

func TestRenderPlaceholderFieldset(t *testing.T) {
	fs := &ast.Fieldset{
		Legend: "Account",
		Fields: []ast.Field{
			&ast.TextInput{ID: "name", Label: "Name"},
		},
	}
	form := &ast.Form{
		ID:           "f",
		Method:       "POST",
		Action:       "/x",
		Placeholders: true,
		Fields:       []ast.Field{fs},
	}
	out, err := Render(form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<fieldset>`) {
		t.Errorf("missing fieldset:\n%s", out)
	}
	if !strings.Contains(out, `<legend>Account</legend>`) {
		t.Errorf("missing legend:\n%s", out)
	}
	if !strings.Contains(out, `<input type="text" id="name" name="name" placeholder="Name">`) {
		t.Errorf("missing placeholder input in fieldset:\n%s", out)
	}
}

func TestRenderPlaceholderRadioGroupKeepsLabels(t *testing.T) {
	rg := &ast.RadioGroup{
		ID:    "color",
		Label: "Color",
		Options: []ast.RadioOption{
			{Value: "red", Label: "Red"},
			{Value: "blue", Label: "Blue", Checked: true},
		},
	}
	form := &ast.Form{
		ID:           "f",
		Method:       "POST",
		Action:       "/x",
		Placeholders: true,
		Fields:       []ast.Field{rg},
	}
	out, err := Render(form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Radio groups keep their labels even in placeholder mode
	if !strings.Contains(out, `<legend>Color</legend>`) {
		t.Errorf("missing legend:\n%s", out)
	}
	if !strings.Contains(out, `<input type="radio" name="color" value="red">`) {
		t.Errorf("missing radio input:\n%s", out)
	}
}

func TestRenderHTMLEscaping(t *testing.T) {
	ti := &ast.TextInput{
		ID:    "x",
		Label: `<script>alert("xss")</script>`,
	}
	out, err := Render(&ast.Form{ID: "f", Method: "POST", Action: "/x", Fields: []ast.Field{ti}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(out, `<script>`) {
		t.Error("HTML not escaped in label")
	}
	if !strings.Contains(out, `&lt;script&gt;`) {
		t.Error("expected escaped script tag")
	}
}

func TestRenderEmptyForm(t *testing.T) {
	out, err := Render(&ast.Form{ID: "f", Method: "GET", Action: "/"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `<form id="f" method="GET" action="/">`) {
		t.Errorf("missing form tag:\n%s", out)
	}
	if !strings.Contains(out, `</form>`) {
		t.Errorf("missing closing form tag:\n%s", out)
	}
}
