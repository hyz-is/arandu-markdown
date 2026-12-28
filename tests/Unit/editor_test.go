package unit_test

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	kyse "github.com/arandu-io/kyse/components"

	markdown "github.com/hyz-is/arandu-markdown"
	"github.com/hyz-is/arandu-markdown/components"
)

// rejected is the page of an attempt that was refused.
type rejected struct{}

func (rejected) FieldError(string) string           { return "Preencha este campo." }
func (rejected) OldOr(name, fallback string) string { return "<b>digitado</b>" }

func editor() components.EditorProps {
	return components.EditorProps{
		Name: "body", Label: "Mensagem", Hint: "Uma dica", Rows: 6, Required: true, Value: "**oi**", Preview: "/previa",
	}
}

func TestTheEditorIsATextareaWithoutAScript(t *testing.T) {
	t.Parallel()

	out := string(components.Editor(editor()))
	for _, want := range []string{
		`for="body"`, `id="body"`, `name="body"`, `rows="6"`, "required", ">**oi**</textarea>",
		`aria-describedby="body-hint"`, `id="body-hint"`, `ypy-post="/previa"`,
		">Escrever</button>", ">Pré-visualizar</button>", `aria-label="Negrito"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the editor lacks %s", want)
		}
	}
	// What only a script can answer is not offered before there is one.
	for _, role := range []string{"toolbar", "tablist"} {
		if !regexp.MustCompile(`(?s)<div[^>]*role="` + role + `"[^>]*\shidden`).MatchString(out) {
			t.Errorf("the %s is drawn before the behaviour is there", role)
		}
	}
	if regexp.MustCompile(`\sstyle=|\son[a-z]+=|<script>`).MatchString(out) {
		t.Error("the editor writes something inline")
	}
}

func TestTheEditorDrawsTheRejectedAttempt(t *testing.T) {
	t.Parallel()

	props := editor()
	props.Page = rejected{}
	out := string(components.Editor(props))
	for _, want := range []string{"&lt;b&gt;digitado&lt;/b&gt;</textarea>", `aria-invalid="true"`, `id="body-error"`, "Preencha este campo."} {
		if !strings.Contains(out, want) {
			t.Errorf("the editor lacks %s", want)
		}
	}
	if strings.Contains(out, "Uma dica") {
		t.Error("the hint is drawn beside the message")
	}
}

func TestTheEditorWithoutAPreviewDrawsNoTabs(t *testing.T) {
	t.Parallel()

	props := editor()
	props.Preview = ""
	out := string(components.Editor(props))
	if strings.Contains(out, "tablist") || strings.Contains(out, "ypy-post") || !strings.Contains(out, "</textarea>") {
		t.Error(out)
	}
}

// TestEveryPublishedPartTakesAClass holds PartNames to what is drawn.
func TestEveryPublishedPartTakesAClass(t *testing.T) {
	t.Parallel()

	for _, page := range []kyse.Page{nil, rejected{}} {
		props := editor()
		props.Page = page
		props.Parts = kyse.Parts{}
		for _, part := range props.PartNames() {
			props.Parts[part] = kyse.PartProps{Class: "mine-" + part}
		}
		out := string(components.Editor(props))
		for _, part := range props.PartNames() {
			if (part == "message") == (page == nil) && (part == "message" || part == "hint") {
				continue
			}
			if page != nil && part == "hint" {
				continue
			}
			if !strings.Contains(out, "mine-"+part) {
				t.Errorf("part %s is published and not drawn", part)
			}
		}
	}
}

func TestTheScriptAnswersEveryCommandOfTheToolbar(t *testing.T) {
	t.Parallel()

	script, err := os.ReadFile("../../assets/markdown-editor.js")
	if err != nil {
		t.Fatal(err)
	}
	attrs := editor().RootAttrs()
	found := 0
	for _, value := range attrs {
		var props struct{ Commands []string }
		if json.Unmarshal([]byte(value), &props) != nil || len(props.Commands) == 0 {
			continue
		}
		found++
		if want := len(editor().Commands().Items); len(props.Commands) != want {
			t.Errorf("%d commands for %d controls", len(props.Commands), want)
		}
		for _, name := range props.Commands {
			if !strings.Contains(string(script), "\t\t"+name+": ") {
				t.Errorf("the script has no command %s", name)
			}
		}
	}
	if found != 1 {
		t.Fatalf("the behaviour's props were found %d times in %v", found, attrs)
	}
}

func TestBothLocalesHaveTheSameLines(t *testing.T) {
	t.Parallel()

	pt, en := markdown.Lines("pt-BR"), markdown.Lines("en")
	if len(pt) == 0 || len(pt) != len(en) {
		t.Fatalf("pt-BR has %d lines and en has %d", len(pt), len(en))
	}
	for key := range pt {
		if _, ok := en[key]; !ok {
			t.Errorf("en lacks %s", key)
		}
	}
}
