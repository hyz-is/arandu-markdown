//go:build kyse

package components

import (
	"html/template"

	"github.com/arandu-io/hesape/view"
	kyse "github.com/arandu-io/kyse/components"
	"github.com/arandu-io/kyse/icons"

	markdown "github.com/hyz-is/arandu-markdown"
)

@go
// EditorBehavior is the name the client behaviour is registered under with
// arandu.ui.define.
const EditorBehavior = "markdown-editor"

// EditorProps is a labelled textarea for Markdown, with a formatting toolbar and
// a preview.
//
// It is TextareaProps with three fields more, so a call that draws a Textarea
// draws an Editor by changing the name. The text travels in the same textarea,
// under the same Name, and without a script the textarea is all there is: the
// toolbar and the tabs start hidden and the behaviour shows them.
//
// The preview is drawn by the server, by the renderer that will draw the text
// once it is sent. The request carries the text and nothing else of the form.
//
// It publishes root, label, input, message, hint, and the parts of what it is
// made of: toolbar and control are the Toolbar's root and controls, list,
// trigger and panel are the Tabs', and content is where the preview is drawn.
type EditorProps struct {
	// ComponentProps is the class, attributes and parts the caller adds.
	kyse.ComponentProps
	// Name is the form field name, and the id the label points at.
	Name string
	// ID is the id the markup carries, and the id the label, the message and
	// the hint hang off. Empty uses Name. Two forms on one page that ask for the
	// same Name need one each.
	ID string
	// Label is the text above the box.
	Label string
	// Value is what the box starts with when nothing was rejected.
	Value string
	// Placeholder is the grey text inside an empty box.
	Placeholder string
	// Hint is the sentence under the box.
	Hint string
	// Page is the screen's own view.Page, which is what this box asks for its
	// message and for what was typed. Nil draws no message and keeps Value.
	Page kyse.Page
	// Rows is the height in lines. Zero draws the browser default.
	Rows int
	// Required marks the box required.
	Required bool
	// Autosize grows and shrinks the box to fit what is in it, with Rows as
	// the floor.
	Autosize bool
	// Preview is the address that renders the text: Module.PreviewURL. Empty
	// draws no tabs, and the toolbar alone above the box.
	Preview string
	// Labels are the editor's own words: Module.Labels. The zero value is the
	// shipped catalogue in markdown.DefaultLocale.
	Labels markdown.Labels
}

// Message is what validation left for this box, or empty.
func (p EditorProps) Message() string {
	if p.Page == nil {
		return ""
	}
	return p.Page.FieldError(p.Name)
}

// Current is what the box is drawn with: what was typed on the rejected
// attempt, and Value when there was none.
func (p EditorProps) Current() string {
	if p.Page == nil {
		return p.Value
	}
	return p.Page.OldOr(p.Name, p.Value)
}

// DescribedBy names the element that explains this box.
func (p EditorProps) DescribedBy() string {
	if p.Message() != "" {
		return p.ElementID() + "-error"
	}
	if p.Hint != "" {
		return p.ElementID() + "-hint"
	}
	return ""
}

// ElementID is the id the markup carries: ID, or Name when ID is empty.
func (p EditorProps) ElementID() string {
	if p.ID != "" {
		return p.ID
	}
	return p.Name
}

// RootAttrs are the outermost element's attributes, with the client bridge
// filled in when the caller named no behaviour of their own.
//
// The commands are in the order of the toolbar's controls, which is how the
// behaviour knows what a control does.
func (p EditorProps) RootAttrs() map[string]string {
	if p.Behavior.Name == "" {
		p.Behavior = kyse.Behavior{Name: EditorBehavior, Props: map[string]any{
			"commands": []string{"bold", "italic", "bullets", "numbers", "link", "quote"},
			"sample":   p.Labels.T("editor.sample_text"),
			"field":    markdown.PreviewField,
			"empty":    p.Labels.T("editor.empty"),
			"failed":   p.Labels.T("editor.failed"),
		}}
	}
	return p.ComponentProps.RootAttrs()
}

// Commands is the toolbar, hidden until the behaviour is there to answer it.
func (p EditorProps) Commands() kyse.ToolbarProps {
	item := func(key string, icon template.HTML) kyse.ToolbarItem {
		return kyse.ToolbarItem{Label: p.Labels.T("editor." + key), Icon: icon, IconOnly: true}
	}
	return kyse.ToolbarProps{
		ComponentProps: kyse.ComponentProps{Parts: kyse.Parts{
			"root": p.hidden("toolbar"), "control": p.Parts["control"],
		}},
		Label: p.Labels.T("editor.toolbar"),
		Items: []kyse.ToolbarItem{
			item("bold", icons.TextB(icons.Props{})),
			item("italic", icons.TextItalic(icons.Props{})),
			item("bullets", icons.ListBullets(icons.Props{})),
			item("numbers", icons.ListNumbers(icons.Props{})),
			item("link", icons.Link(icons.Props{})),
			item("quote", icons.Quotes(icons.Props{})),
		},
	}
}

// Views are the two tabs: the box, and the preview of what is in it.
func (p EditorProps) Views() kyse.TabsProps {
	return kyse.TabsProps{
		ComponentProps: kyse.ComponentProps{Parts: kyse.Parts{
			"list": p.hidden("list"), "trigger": p.Parts["trigger"], "panel": p.Parts["panel"],
		}},
		ID:    p.ElementID() + "-editor",
		Label: p.Labels.T("editor.tabs"),
		Tabs: []kyse.Tab{
			{ID: "write", Label: p.Labels.T("editor.write"), Panel: p.Input()},
			{ID: "preview", Label: p.Labels.T("editor.preview"), Panel: EditorPreview(EditorPreviewProps{EditorProps: p})},
		},
	}
}

// Input is the toolbar and the box.
func (p EditorProps) Input() template.HTML { return EditorInput(EditorInputProps{EditorProps: p}) }

// hidden is a part as the caller styled it, with the hidden attribute added.
func (p EditorProps) hidden(part string) kyse.PartProps {
	own := p.Parts[part]
	attrs := kyse.Attrs{"hidden": "hidden"}
	for name, value := range own.Attrs {
		attrs[name] = value
	}
	own.Attrs = attrs
	return own
}

// PartNames are the parts this component publishes.
func (p EditorProps) PartNames() []string {
	return []string{"root", "label", "list", "trigger", "panel", "toolbar", "control", "input", "content", "message", "hint"}
}
@endgo

<div
	data-part="root"
	class="{{ .RootClass("field") }}"
	@attributes(.RootAttrs())
>
	<label
		data-part="label"
		class="{{ .PartClass("label", "label") }}"
		for="{{ .ElementID() }}"
		@attributes(.PartAttrs("label"))
	>{{ .Label }}</label>

	@if(.Preview != "")
		{!! kyse.Tabs(.Views()) !!}
	@endif
	@if(.Preview == "")
		{!! .Input() !!}
	@endif

	@if(.Message() != "")
		<p
			data-part="message"
			id="{{ .ElementID() }}-error"
			class="{{ .PartClass("message", "text-destructive text-sm") }}"
			@attributes(.PartAttrs("message"))
		>{{ .Message() }}</p>
	@endif
	@if(.Message() == "")
		@if(.Hint != "")
			<p
				data-part="hint"
				id="{{ .ElementID() }}-hint"
				class="{{ .PartClass("hint", "text-muted-foreground text-sm") }}"
				@attributes(.PartAttrs("hint"))
			>{{ .Hint }}</p>
		@endif
	@endif
	<script src="{{ view.Asset(markdown.ScriptAsset) }}" defer></script>
</div>
