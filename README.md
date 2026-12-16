# April UI Go

April UI components for Laravel Go 0.3.0, rendered with Go's `html/template` and powered by Alpine.js.
Version 0.1.0 is an initial POC with 109 component views.

[Docs repository](https://github.com/yungifez/april-ui-docs-go) · [Rust port](https://github.com/yungifez/april-ui-rust) · [Original April UI](https://aprilui.dev)

## Status and limitations

- **Early POC:** the API can change as Laravel Go develops. Compatibility with later framework versions is not established.
- **Pinned framework:** this release targets `go.laravel.com` v0.3.0 and Go 1.27 or later.
- **JavaScript interactions:** Go renders the views. Alpine.js handles browser state, keyboard controls, and interactive behavior.
- **No Livewire integration:** the PHP package's Livewire bindings and server-side data-table adapter are not supported.
- **Native `html/template` API:** render components with `{{template}}`, a `dict` of data, and `render` for nested markup. Blade tags are not available.
- **No PHP tooling:** Artisan publishing, update, doctor, and MCP commands belong to the PHP package.
- **Application integration:** connect server validation and data loading yourself. Pass validation text through `input-group`'s `Message`.
- **Tailwind scope:** the prebuilt stylesheet covers package components. Compile additional application utilities with your own Tailwind CSS 4 build.
- **Class merging:** [`tailwind-merge-go`](https://github.com/Oudwins/tailwind-merge-go) resolves utility conflicts. PHP `tailwind_merge` configuration is not supported.
- **Port coverage:** 109 views are included. This does not guarantee complete API or visual parity with every PHP component and integration.

The port has automated render and browser checks. Treat this release as a POC to evaluate and iterate on.
This is an independent port, not an official Laravel package.

## Install

```sh
go get github.com/yungifez/april-ui-go
```

The module embeds prebuilt styles and scripts. Node.js is required only when rebuilding those assets.

### Register the package

Add the package to your application options:

```go
import april "github.com/yungifez/april-ui-go"

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{april.New()},
		// Keep your routes, views, and other options here.
	}
}
```

The package registers its views under the `april` namespace, its assets under `/vendor/april/`, and its view functions.

### Load the assets

Add these tags to the `<head>` of your layout:

```gotemplate
<link rel="stylesheet" href="{{vendorAsset "april" "april.css"}}">
<script defer src="{{vendorAsset "april" "april.js"}}"></script>
```

The standalone script starts Alpine and includes its focus, collapse, and anchor plugins. Load it once.

### Render a component

Each component is a view named `april::<component>` that takes one map of data:

```gotemplate
{{template "april::button" (dict "Slot" "Save" "Variant" "outline" "Attrs" (dict "id" "save"))}}
```

`Slot` supplies the main content. Auxiliary content uses fields such as `Trigger`, `Content`, `Title`, and `Description`.
`Attrs` holds root attributes; `TriggerAttrs`, `ContentAttrs`, and similar fields target inner elements where supported.
Options use the PHP prop names in PascalCase, such as `Variant`, `Size`, `DefaultValue`, and `Looping`.

Strings are escaped. Pass markup with `render`, which renders a template and returns trusted HTML:

```gotemplate
{{template "april::dialog" (dict
	"Trigger" (render "profile.trigger" .)
	"Content" (render "profile.content" .)
	"Attrs" (dict "dismissable" true))}}

{{define "profile.trigger"}}{{template "april::button" (dict "Slot" "Edit profile")}}{{end}}

{{define "profile.content"}}
	{{template "april::dialog-header" (dict "Title" "Edit profile" "Description" "Update your details.")}}
	{{template "april::input" (dict "Attrs" (dict "name" "name" "placeholder" "Your name"))}}
	{{template "april::button" (dict "Slot" "Close" "Attrs" (dict "x-bind" "closeButton"))}}
{{end}}
```

Handlers can also pass `template.HTML` values for trusted markup.
`april.Components` lists the package's component view names.

### Attributes

`class` and `style` in `Attrs` merge with the component defaults; a later Tailwind utility replaces a conflicting default.
Other attributes replace the defaults. `true` renders a boolean attribute and `false` or `nil` omits it.
Alpine attributes such as `x-on:click` and `x-bind` pass through unchanged.

The package's view functions are available to your views too, for example `aprilAttrs`, `aprilClass`, `aprilMerge`, and `aprilJSON`.

## Optional editor

Load the editor bundle before the standalone script, only on pages that render `april::editor`:

```gotemplate
<script defer src="{{vendorAsset "april" "editor.js"}}"></script>
<script defer src="{{vendorAsset "april" "april.js"}}"></script>
```

TipTap stays out of the core bundle. The editor stores HTML; connect persistence and validation in your application.

## Existing Alpine applications

Use `april.esm.js` instead of the standalone script when your application already starts Alpine.
Resolve its URL with `vendorAsset "april" "april.esm.js"`, or copy the file into your application bundle.
Import `registerApril`, register Alpine's focus, collapse, and anchor plugins, then call `registerApril(Alpine)` before starting Alpine once.

For the editor, import `editor` from `editor.esm.js` and register it with `Alpine.data('editor', editor)` before starting Alpine.
Both ESM files are in the module's `dist` directory and served as vendor assets.

## Overrides and application styles

The package embeds its views and assets. Copy the files you need from `resources/views` or `dist` into your application to customize them.

Use your application's Tailwind CSS 4 build for classes added to application views.
The package's `resources/theme.css` contains its theme tokens and component selectors for integration with a custom build.

Interactive tables accept `Data`, `Columns`, and pagination options. Use `CellSlots` keyed by column key for custom cells.
Handle query and selection events in your application when another system owns the data.

## Develop locally

Node.js 22 or later is required to rebuild assets.

```sh
git clone https://github.com/yungifez/april-ui-go.git
cd april-ui-go
npm ci
npm run build
APP_KEY=base64:$(openssl rand -base64 32) go run ./examples/serve serve --host 127.0.0.1 --port 8787
```

Open http://127.0.0.1:8787. The docs repository uses a `replace` directive to test a sibling checkout of this module.

## Check

```sh
npm ci
npm run build
gofmt -l .
go vet ./...
go test ./...
npx playwright install chromium
npm run test:browser -- --workers=1
```

The docs repository contains the component-page and interaction browser checks.

## License

MIT. The original April UI markup, theme, and JavaScript use the included [license](LICENSE.md).
