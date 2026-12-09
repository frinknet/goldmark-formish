package extender

import (
	"strings"
	"testing"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/util"
)

func TestFormishBlockKind(t *testing.T) {
	fb := &formishBlock{HTML: "<div></div>"}
	if fb.Kind() != kindFormish {
		t.Errorf("Kind() = %v, want %v", fb.Kind(), kindFormish)
	}
}

func TestFormishBlockDump(t *testing.T) {
	fb := &formishBlock{HTML: "<div></div>"}
	// Dump should not panic
	fb.Dump(nil, 0)
}

type testBufWriter struct {
	strings.Builder
}

func (w *testBufWriter) Available() int { return 0 }
func (w *testBufWriter) Buffered() int  { return 0 }
func (w *testBufWriter) Flush() error   { return nil }
func (w *testBufWriter) WriteByte(c byte) error {
	return w.Builder.WriteByte(c)
}
func (w *testBufWriter) WriteRune(r rune) (int, error) {
	return w.Builder.WriteRune(r)
}

var _ util.BufWriter = (*testBufWriter)(nil)

func TestFormishRendererRender(t *testing.T) {
	w := &testBufWriter{}
	fb := &formishBlock{HTML: "<form></form>"}
	r := &formishRenderer{}

	status, err := r.Render(w, nil, fb, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != ast.WalkContinue {
		t.Errorf("status = %v, want %v", status, ast.WalkContinue)
	}
	if w.String() != "<form></form>" {
		t.Errorf("output = %q, want %q", w.String(), "<form></form>")
	}

	// entering=false should not write
	w2 := &testBufWriter{}
	status, err = r.Render(w2, nil, fb, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w2.String() != "" {
		t.Errorf("expected no output when entering=false, got %q", w2.String())
	}
}

func TestErrorCard(t *testing.T) {
	card := ErrorCard(&testError{msg: "test error"})
	if !strings.Contains(card, "formish: test error") {
		t.Errorf("unexpected error card:\n%s", card)
	}
	if !strings.Contains(card, `class="formish-error"`) {
		t.Errorf("missing error card class:\n%s", card)
	}
}

func TestErrorCardEscapesHTML(t *testing.T) {
	card := ErrorCard(&testError{msg: "<script>alert('xss')</script>"})
	if strings.Contains(card, "<script>") {
		t.Error("error card should escape HTML")
	}
	if !strings.Contains(card, "&lt;script&gt;") {
		t.Errorf("expected escaped script tag:\n%s", card)
	}
}

func TestEscapeHTML(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"plain", "plain"},
		{"<", "&lt;"},
		{">", "&gt;"},
		{"&", "&amp;"},
		{`"`, "&quot;"},
		{`'`, "&#39;"},
		{"<div>", "&lt;div&gt;"},
		{"a & b", "a &amp; b"},
	}
	for _, tt := range tests {
		if got := escapeHTML(tt.input); got != tt.want {
			t.Errorf("escapeHTML(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestErrorCardWrapper(t *testing.T) {
	// errorCard just wraps ErrorCard
	card := errorCard(&testError{msg: "wrapped"})
	if !strings.Contains(card, "formish: wrapped") {
		t.Errorf("unexpected error card:\n%s", card)
	}
}

// testError implements error
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
