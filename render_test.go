package april_test

import (
	"fmt"
	"html/template"
	"strings"
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/view"

	april "github.com/yungifez/april-ui-go"
)

func newApp(t testing.TB, views fstest.MapFS) *laraveltest.Client {
	t.Helper()
	if views == nil {
		views = fstest.MapFS{}
	}

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{april.New()},
		Views:    views,
	}, laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))
}

func render(t *testing.T, client *laraveltest.Client, name string, data any) string {
	t.Helper()
	html, err := view.Render(client.Context(), name, data)
	if err != nil {
		t.Fatalf("render %s: %v", name, err)
	}

	return string(html)
}

func assertContains(t *testing.T, html string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(html, w) {
			t.Errorf("missing %q in:\n%s", w, html)
		}
	}
}

func TestEveryComponentRenders(t *testing.T) {
	client := newApp(t, nil)
	for _, name := range april.Components {
		t.Run(name, func(t *testing.T) {
			html := render(t, client, "april::"+name, map[string]any{"Slot": "Inside"})
			if strings.TrimSpace(html) == "" {
				t.Fatal("rendered nothing")
			}
		})
	}
}

func TestButtonEscapesContentAndForwardsAttributes(t *testing.T) {
	html := render(t, newApp(t, nil), "april::button", map[string]any{
		"Slot":    "<b>Save</b>",
		"Variant": "outline",
		"Attrs":   map[string]any{"class": "px-8", "x-on:click": "open = !open", "disabled": true, "hidden": false},
	})
	assertContains(t, html, "&lt;b&gt;Save&lt;/b&gt;", `data-slot="button"`, `type="button"`, `x-on:click="open = !open"`, " disabled", "border-input", "px-8")
	if strings.Contains(html, "px-4") || strings.Contains(html, "hidden") {
		t.Errorf("class conflict or false attribute kept: %s", html)
	}
}

func TestComponentsComposeWithRenderedBlocks(t *testing.T) {
	client := newApp(t, fstest.MapFS{
		"page.html": {Data: []byte(`{{template "april::dialog" (dict
	"Trigger" (render "trigger" .)
	"Content" (render "content" .)
)}}
{{define "trigger"}}{{template "april::button" (dict "Slot" "Open")}}{{end}}
{{define "content"}}{{template "april::dialog-header" (dict "Title" .Title "Level" 3)}}{{end}}`)},
	})
	html := render(t, client, "page", map[string]any{"Title": "Edit <profile>"})
	assertContains(t, html, `data-slot="dialog"`, `x-data="dialog(false, false)"`, ">Open</button>", `<h3 class="text-lg font-semibold leading-none tracking-tight" data-slot="dialog-title"`, "Edit &lt;profile&gt;")
}

func TestSlotsAcceptTrustedHTML(t *testing.T) {
	html := render(t, newApp(t, nil), "april::card", map[string]any{
		"Title":   "Plan",
		"Content": template.HTML("<strong>Pro</strong>"),
		"Attrs":   map[string]any{"header-class": "gap-4", "id": "plan"},
	})
	assertContains(t, html, "<strong>Pro</strong>", `class="gap-4 flex flex-col`, `id="plan"`, "<h2")
}

func TestAlpineExpressionsAreJSON(t *testing.T) {
	client := newApp(t, nil)
	assertContains(t, render(t, client, "april::tabs", map[string]any{"DefaultValue": `a"b`}), `x-data="tabs(&#34;a\&#34;b&#34;, &#34;automatic&#34;)"`)
	assertContains(t, render(t, client, "april::select", map[string]any{"Multiple": true, "Name": "tags"}), `x-data="select(true, false)"`, `name="tags"`, " multiple")
}

func TestStepsWorkOutStates(t *testing.T) {
	html := render(t, newApp(t, nil), "april::steps", map[string]any{
		"Current": 2,
		"Items":   []map[string]any{{"label": "Cart", "href": "/cart"}, {"label": "Pay"}, {"label": "Done"}},
		"Attrs":   map[string]any{"id": "checkout"},
	})
	assertContains(t, html, `data-state="completed"`, `href="/cart"`, `aria-current="step"`, `data-state="inactive"`, `id="checkout-title-3"`)
}

func TestAssetsAreServed(t *testing.T) {
	client := newApp(t, nil)
	client.Get("/vendor/april/april.css").AssertOK()
	client.Get("/vendor/april/april.js").AssertOK()
}

func TestExplicitClassesReplaceConflictingDefaults(t *testing.T) {
	html := render(t, newApp(t, nil), "april::button", map[string]any{
		"Slot":  "Small icon",
		"Size":  "icon",
		"Attrs": map[string]any{"class": "h-7 w-7", "data-check": "<safe>"},
	})
	assertContains(t, html, "h-7 w-7", `data-check="&lt;safe&gt;"`)
	if strings.Contains(html, "h-10") || strings.Contains(html, "w-10") {
		t.Errorf("conflicting default kept: %s", html)
	}
}

func TestAlpineConfigurationIsEscaped(t *testing.T) {
	payload := `"'><script>alert(1)</script>`
	client := newApp(t, nil)
	html := render(t, client, "april::banner", map[string]any{"Slot": "Announcement", "Position": "none", "TransitionEnterStart": payload}) +
		render(t, client, "april::tabs", map[string]any{"DefaultValue": payload}) +
		render(t, client, "april::combobox", map[string]any{"Value": payload})
	assertContains(t, html, "Announcement", "&#34;")
	if strings.Contains(html, "<script>") {
		t.Errorf("payload not escaped: %s", html)
	}
}

func TestNestedBlocksKeepMarkupAndEscapeText(t *testing.T) {
	client := newApp(t, fstest.MapFS{
		"nested.html": {Data: []byte(`{{template "april::dialog" (dict
	"Trigger" (render "nested.trigger" .)
	"Content" (render "nested.content" .)
	"Attrs" (dict "dismissable" true)
	"ContentAttrs" (dict "class" "sm:max-w-[425px]" "data-nested" "yes"))}}
{{define "nested.trigger"}}{{template "april::button" (dict "Slot" "Edit profile")}}{{end}}
{{define "nested.description"}}<strong>Change your profile details.</strong>{{end}}
{{define "nested.close"}}<span>Close</span>{{end}}
{{define "nested.content"}}
{{template "april::dialog-header" (dict "Title" .Title "Description" (render "nested.description" .))}}
{{template "april::button" (dict "Slot" (render "nested.close" .) "Attrs" (dict "x-bind" "closeButton"))}}
{{end}}`)},
	})
	html := render(t, client, "nested", map[string]any{"Title": "<script>Untrusted</script>"})
	assertContains(t, html, `data-nested="yes"`, "sm:max-w-[425px]", "<strong>Change your profile details.</strong>", "<span>Close</span>", "&lt;script&gt;Untrusted&lt;/script&gt;")
	if strings.Contains(html, "<script>") {
		t.Errorf("title not escaped: %s", html)
	}
	for _, slot := range []string{`data-slot="dialog"`, `data-slot="dialog-title"`} {
		if n := strings.Count(html, slot); n != 1 {
			t.Errorf("%s rendered %d times", slot, n)
		}
	}
}

func TestAccordionRendersAnyNumberOfItems(t *testing.T) {
	client := newApp(t, fstest.MapFS{
		"accordion-list.html": {Data: []byte(`{{template "april::accordion" (dict "Type" "single" "Collapsible" true "Slot" (render "accordion-list.items" .))}}
{{define "accordion-list.items"}}{{range .Items}}{{template "april::accordion-item" (dict "Trigger" .Title "Content" .Content)}}{{end}}{{end}}`)},
	})
	for _, count := range []int{0, 1, 3, 17, 100} {
		items := make([]map[string]string, count)
		for i := range items {
			items[i] = map[string]string{"Title": fmt.Sprintf("Question %d", i), "Content": fmt.Sprintf("Answer %d", i)}
		}
		html := render(t, client, "accordion-list", map[string]any{"Items": items})
		if n := strings.Count(html, `data-slot="accordion-item"`); n != count {
			t.Errorf("%d items rendered %d", count, n)
		}
		for i := range count {
			assertContains(t, html, fmt.Sprintf("Question %d", i), fmt.Sprintf("Answer %d", i))
		}
	}
}

func TestOmittedAlpineValuesUseComponentDefaults(t *testing.T) {
	client := newApp(t, nil)
	command := render(t, client, "april::command", map[string]any{})
	if strings.Contains(command, "command(null)") {
		t.Errorf("command passed null to Alpine:\n%s", command)
	}
	chart := render(t, client, "april::chart", map[string]any{})
	if strings.Contains(chart, "null") {
		t.Errorf("chart passed null to Alpine:\n%s", chart)
	}
}
