package ast

// Form is the top-level formish block.
type Form struct {
	ID           string
	Classes      []string
	Method       string
	Action       string
	Placeholders bool
	Fields       []Field
}

// Field is a single form field or group.
type Field interface {
	field()
}

// ---- Radio group ----

type RadioGroup struct {
	ID      string
	Label   string
	Options []RadioOption
}

func (RadioGroup) field() {}

type RadioOption struct {
	Value   string
	Label   string
	Checked bool
	Attrs   map[string]string
}

// ---- Checkbox group ----

type CheckboxGroup struct {
	ID      string
	Label   string
	Options []CheckboxOption
}

func (CheckboxGroup) field() {}

type CheckboxOption struct {
	Value   string
	Label   string
	Checked bool
}

// ---- Text input ----

type TextInput struct {
	ID          string
	Label       string
	Placeholder string
	Required    bool
	Attrs       map[string]string
}

func (TextInput) field() {}

// ---- Select ----

type Select struct {
	ID      string
	Label   string
	Options []SelectOption
}

func (Select) field() {}

type SelectOption struct {
	Value    string
	Label    string
	Selected bool
}

// ---- Textarea ----

type Textarea struct {
	ID          string
	Name        string
	Placeholder string
	Attrs       map[string]string
}

func (Textarea) field() {}

// ---- Hidden ----

type Hidden struct {
	ID    string
	Name  string
	Value string
}

func (Hidden) field() {}

// ---- Button ----

type Button struct {
	Label string
	ID    string
	Type  string
}

func (Button) field() {}

// ---- Fieldset ----

type Fieldset struct {
	Legend string
	Fields []Field
}

func (Fieldset) field() {}
