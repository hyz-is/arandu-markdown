//go:build kyse

package components

import (
	kyse "github.com/arandu-io/kyse/components"
)

@go
// EditorInputProps is the half of the Editor a person writes in: the toolbar and
// the box. The Editor draws it; a page draws the Editor.
type EditorInputProps struct {
	// EditorProps are the props of the Editor it belongs to.
	EditorProps
}
@endgo

{!! kyse.Toolbar(.Commands()) !!}
<textarea
	data-part="input"
	class="{{ .PartClass("input", "textarea") }}"
	id="{{ .ElementID() }}"
	name="{{ .Name }}"
	@if(.Autosize)
		data-autosize="true"
	@endif
	@if(.Rows > 0)
		rows="{{ .Rows }}"
	@endif
	@if(.Placeholder != "")
		placeholder="{{ .Placeholder }}"
	@endif
	@if(.DescribedBy() != "")
		aria-describedby="{{ .DescribedBy() }}"
	@endif
	@if(.Message() != "")
		aria-invalid="true"
	@endif
	@if(.Required)
		required
	@endif
	@attributes(.PartAttrs("input"))
>{{ .Current() }}</textarea>
