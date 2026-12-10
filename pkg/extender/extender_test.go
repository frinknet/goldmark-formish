package extender_test

import (
	"strings"
	"testing"

	formish "github.com/frinknet/goldmark-formish"
)

func TestRenderFormishBlockWithMarkdown(t *testing.T) {
	input := "Some intro text.\n\n!=form.account POST /submit\n\n#email: Email\n\n!/=\n\nSome **outro** text.\n"
	out, err := formish.Render([]byte(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(string(out), "<p>Some intro text.</p>") {
		t.Errorf("missing intro paragraph:\n%s", out)
	}
	if !strings.Contains(string(out), `<input type="text" id="email" name="email" placeholder="Email">`) {
		t.Errorf("missing placeholder input:\n%s", out)
	}
	if !strings.Contains(string(out), "<p>Some <strong>outro</strong> text.</p>") {
		t.Errorf("missing outro paragraph:\n%s", out)
	}
}

func TestRenderMultipleFormishBlocks(t *testing.T) {
	input := "!=form.first POST /one\n#a: A\n!/=\n\nmiddle\n\n!#form.second GET /two\n#b: B\n!/#\n"
	out, err := formish.Render([]byte(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(string(out), `placeholder="A"`) {
		t.Errorf("missing first block placeholder:\n%s", out)
	}
	if !strings.Contains(string(out), `<label for="b">B</label>`) {
		t.Errorf("missing second block label:\n%s", out)
	}
	if !strings.Contains(string(out), "<p>middle</p>") {
		t.Errorf("missing middle paragraph:\n%s", out)
	}
}

func TestRenderUnclosedPlaceholderBlock(t *testing.T) {
	input := "!=form POST /submit\n#email: Email\n"
	out, err := formish.Render([]byte(input))
	if err == nil {
		t.Error("expected error for unclosed placeholder block")
	}
	if err != nil && !strings.Contains(err.Error(), "missing !/=") {
		t.Errorf("unexpected error: %v", err)
	}
	_ = out
}

func TestRenderUnclosedLabelBlock(t *testing.T) {
	input := "!#form POST /submit\n#email: Email\n"
	out, err := formish.Render([]byte(input))
	if err == nil {
		t.Error("expected error for unclosed label block")
	}
	if err != nil && !strings.Contains(err.Error(), "missing !/#") {
		t.Errorf("unexpected error: %v", err)
	}
	_ = out
}

func TestRenderPlaceholderFullForm(t *testing.T) {
	input := "!=form.contact POST /submit\n\n--(Account)\n#name*: Name\n#email: Email\n#bio: Bio\n____\n\n([ Submit ])#btn:submit\n!/=\n"
	out, err := formish.Render([]byte(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(string(out), `placeholder="Name"`) {
		t.Errorf("missing name placeholder:\n%s", out)
	}
	if !strings.Contains(string(out), `placeholder="Email"`) {
		t.Errorf("missing email placeholder:\n%s", out)
	}
	if !strings.Contains(string(out), `placeholder="Bio"`) {
		t.Errorf("missing bio placeholder:\n%s", out)
	}
	if strings.Contains(string(out), `<label for="name">`) {
		t.Errorf("unexpected label for name:\n%s", out)
	}
	if strings.Contains(string(out), `<label for="email">`) {
		t.Errorf("unexpected label for email:\n%s", out)
	}
	if !strings.Contains(string(out), `<fieldset>`) {
		t.Errorf("missing fieldset:\n%s", out)
	}
	if !strings.Contains(string(out), `<legend>Account</legend>`) {
		t.Errorf("missing legend:\n%s", out)
	}
}
