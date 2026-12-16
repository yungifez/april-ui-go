package april

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"html/template"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"
	"unicode/utf8"

	twmerge "github.com/Oudwins/tailwind-merge-go"
)

var nextID atomic.Uint64

// Funcs returns the view functions that April UI's views use. Every name
// starts with april, so they never replace an application's own helpers.
func Funcs() template.FuncMap {
	return template.FuncMap{
		"aprilAttrs":        Attrs,
		"aprilClass":        Class,
		"aprilExcept":       except,
		"aprilOnly":         only,
		"aprilWith":         with,
		"aprilGet":          get,
		"aprilHas":          has,
		"aprilFilled":       filled,
		"aprilJSON":         toJSON,
		"aprilSplit":        split,
		"aprilUid":          uid,
		"aprilID":           id,
		"aprilHeading":      heading,
		"aprilBool":         boolString,
		"aprilMerge":        Merge,
		"aprilPercent":      percent,
		"aprilInt":          toInt,
		"aprilClamp":        clamp,
		"aprilSteps":        Steps,
		"aprilEditorButton": editorButton,
	}
}

// Attrs renders attrs with a component's defaults. A class or style that
// attrs holds adds to the default, and any other attribute replaces it.
// Tailwind classes that conflict resolve in favor of the later class, so
// a page's class overrides the component's. A true value renders the bare
// name, and false or nil leaves the attribute out. Each value is escaped as
// html/template escapes it in that attribute.
func Attrs(attrs any, defaults ...any) (template.HTMLAttr, error) {
	merged := map[string][]any{}
	for _, source := range defaults {
		for name, value := range toMap(source) {
			merged[name] = append(merged[name], value)
		}
	}
	for name, value := range toMap(attrs) {
		if (name == "class" || name == "style") && merged[name] != nil {
			merged[name] = append(merged[name], value)
			continue
		}
		merged[name] = []any{value}
	}

	var rendered []string
	for _, name := range slices.Sorted(maps.Keys(merged)) {
		if !validAttrName(name) {
			return "", fmt.Errorf("april: %q isn't a valid attribute name", name)
		}
		values := merged[name]
		switch name {
		case "class":
			class := Class(values...)
			if class == "" {
				continue
			}
			values = []any{class}
		case "style":
			values = declarations(values)
			if len(values) == 0 {
				continue
			}
		}
		if len(values) == 1 {
			if value, ok := values[0].(bool); ok {
				if value {
					rendered = append(rendered, name)
				}
				continue
			}
			if values[0] == nil {
				continue
			}
		}
		escaped := make([]string, 0, len(values))
		for _, value := range values {
			if value == nil {
				continue
			}
			value, err := attrValue(name, value)
			if err != nil {
				return "", err
			}
			escaped = append(escaped, value)
		}
		separator := " "
		if name == "style" {
			separator = "; "
		}
		rendered = append(rendered, name+`="`+strings.Join(escaped, separator)+`"`)
	}

	return template.HTMLAttr(strings.Join(rendered, " ")), nil
}

// Merge returns attrs with a component's defaults as a map, for a component
// that passes its attributes on to another component. A class or style in
// attrs adds to the default, and any other attribute replaces it.
func Merge(attrs any, defaults any) map[string]any {
	merged := maps.Clone(toMap(defaults))
	if merged == nil {
		merged = map[string]any{}
	}
	for name, value := range toMap(attrs) {
		if previous, ok := merged[name]; ok && previous != nil && value != nil {
			switch name {
			case "class":
				merged[name] = classText(previous) + " " + classText(value)
				continue
			case "style":
				merged[name] = fmt.Sprint(previous) + "; " + fmt.Sprint(value)
				continue
			}
		}
		merged[name] = value
	}

	return merged
}

// Class joins classes and resolves conflicting Tailwind utilities, keeping
// the last of each conflicting group.
func Class(classes ...any) string {
	var parts []string
	for _, class := range classes {
		parts = append(parts, classText(class))
	}

	list := strings.Fields(strings.Join(parts, " "))
	kept := map[string]bool{}
	for _, class := range strings.Fields(twmerge.Merge(strings.Join(list, " "))) {
		kept[class] = true
	}
	// twmerge returns the classes in map order, so keep each surviving class
	// at its last position, as tailwind-merge does.
	merged := make([]string, 0, len(kept))
	for i := len(list) - 1; i >= 0; i-- {
		if kept[list[i]] {
			merged = append(merged, list[i])
			delete(kept, list[i])
		}
	}
	slices.Reverse(merged)

	return strings.Join(merged, " ")
}

func classText(class any) string {
	switch c := class.(type) {
	case nil, bool:
		return ""
	case string:
		return c
	case []string:
		return strings.Join(c, " ")
	case []any:
		parts := make([]string, len(c))
		for i, part := range c {
			parts[i] = classText(part)
		}
		return strings.Join(parts, " ")
	}

	return fmt.Sprint(class)
}

func declarations(styles []any) []any {
	var split []any
	for _, style := range styles {
		text, ok := style.(string)
		if !ok {
			split = append(split, style)
			continue
		}
		for declaration := range strings.SplitSeq(text, ";") {
			if declaration = strings.TrimSpace(declaration); declaration != "" {
				split = append(split, declaration)
			}
		}
	}

	return split
}

func validAttrName(name string) bool {
	return name != "" && utf8.ValidString(name) && !strings.ContainsFunc(name, func(r rune) bool {
		return unicode.IsControl(r) || strings.ContainsRune(" \"'<=>/", r)
	})
}

var attrTemplates sync.Map

func attrValue(name string, value any) (string, error) {
	tmpl, ok := attrTemplates.Load(name)
	if !ok {
		parsed, err := template.New(name).Delims("\x01", "\x02").Parse("<a " + name + "=\"\x01.\x02\">")
		if err != nil {
			return "", err
		}
		tmpl, _ = attrTemplates.LoadOrStore(name, parsed)
	}

	var out strings.Builder
	if err := tmpl.(*template.Template).Execute(&out, value); err != nil {
		return "", err
	}

	return strings.TrimSuffix(strings.TrimPrefix(out.String(), "<a "+name+`="`), `">`), nil
}

// toMap returns m's entries keyed by string, for any map a view passes.
func toMap(m any) map[string]any {
	switch v := m.(type) {
	case nil:
		return nil
	case map[string]any:
		return v
	case map[string]string:
		out := make(map[string]any, len(v))
		for key, value := range v {
			out[key] = value
		}
		return out
	}
	rv := reflect.ValueOf(m)
	if rv.Kind() != reflect.Map {
		return nil
	}
	out := make(map[string]any, rv.Len())
	for iter := rv.MapRange(); iter.Next(); {
		out[fmt.Sprint(iter.Key().Interface())] = iter.Value().Interface()
	}

	return out
}

func except(m any, names ...string) map[string]any {
	out := maps.Clone(toMap(m))
	if out == nil {
		out = map[string]any{}
	}
	for _, name := range names {
		delete(out, name)
	}

	return out
}

func only(m any, names ...string) map[string]any {
	source := toMap(m)
	out := map[string]any{}
	for _, name := range names {
		if value, ok := source[name]; ok {
			out[name] = value
		}
	}

	return out
}

// with returns a copy of m with the given names and values set.
func with(m any, pairs ...any) (map[string]any, error) {
	if len(pairs)%2 != 0 {
		return nil, fmt.Errorf("aprilWith takes names and values in pairs, but has %d arguments", len(pairs))
	}
	out := maps.Clone(toMap(m))
	if out == nil {
		out = map[string]any{}
	}
	for i := 0; i < len(pairs); i += 2 {
		out[fmt.Sprint(pairs[i])] = pairs[i+1]
	}

	return out, nil
}

// get returns m's value for key, or fallback when m doesn't hold it or
// holds nil.
func get(m any, key any, fallback ...any) any {
	var missing any
	if len(fallback) > 0 {
		missing = fallback[0]
	}
	if key == nil {
		return missing
	}
	if value, ok := toMap(m)[fmt.Sprint(key)]; ok && value != nil {
		return value
	}

	return missing
}

// has reports whether m holds key with a value other than nil or false.
func has(m any, key string) bool {
	value, ok := toMap(m)[key]
	if !ok || value == nil {
		return false
	}
	if b, isBool := value.(bool); isBool {
		return b
	}

	return true
}

// filled reports whether value holds more than whitespace.
func filled(value any) bool {
	if value == nil {
		return false
	}
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v) != ""
	case template.HTML:
		return strings.TrimSpace(string(v)) != ""
	case bool:
		return v
	}
	truth, _ := template.IsTrue(value)

	return truth
}

func toJSON(value any) (string, error) {
	encoded, err := json.Marshal(value)

	return string(encoded), err
}

func split(value any, separator string) []string {
	text := strings.TrimSpace(fmt.Sprint(value))
	if value == nil || text == "" {
		return nil
	}
	parts := strings.Split(text, separator)
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}

	return parts
}

func uid() string {
	return "april-" + strconv.FormatUint(nextID.Add(1), 10)
}

// id derives a stable element id from value.
func id(value any) string {
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(fmt.Sprint(value)))

	return fmt.Sprintf("april-%x", hash.Sum64())
}

// heading clamps a heading level to 1 through 6, with 2 for anything else.
func heading(value any) int {
	level, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(value)))
	if value == nil || err != nil {
		return 2
	}

	return min(max(level, 1), 6)
}

// percent returns value as a percentage of total, from 0 to 100.
func percent(value, total any) string {
	v, _ := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(value)), 64)
	t, _ := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(total)), 64)
	if t <= 0 {
		return "0"
	}

	return strconv.FormatFloat(min(100, max(0, v/t*100)), 'f', -1, 64)
}

// toInt converts value to an integer, or 0 when it isn't a number.
func toInt(value any) int {
	text := strings.TrimSpace(fmt.Sprint(value))
	if n, err := strconv.Atoi(text); err == nil {
		return n
	}
	f, _ := strconv.ParseFloat(text, 64)

	return int(f)
}

// boolString writes a value's truth as the JavaScript literal true or false.
func boolString(value any) string {
	if filled(value) {
		return "true"
	}

	return "false"
}

func clamp(value, low, high int) int {
	return min(high, max(low, value))
}

// Step is one item of the steps component, with its state worked out.
type Step struct {
	Index       int
	Step        any
	State       string
	Label       any
	Href        any
	Description any
	Linked      bool
	Last        bool
}

// Steps works out each step's state from its explicit state or its position
// relative to current.
func Steps(items any, current any) []Step {
	list := reflect.ValueOf(items)
	if list.Kind() != reflect.Slice && list.Kind() != reflect.Array {
		return nil
	}
	currentText := fmt.Sprint(current)
	currentNumber, _ := strconv.ParseFloat(currentText, 64)
	steps := make([]Step, 0, list.Len())
	for i := range list.Len() {
		item := toMap(list.Index(i).Interface())
		index := i + 1
		step := item["step"]
		if step == nil {
			step = item["value"]
		}
		if step == nil {
			step = index
		}
		var state string
		switch strings.ToLower(fmt.Sprint(valueOr(item["state"], ""))) {
		case "complete", "completed":
			state = "completed"
		case "current", "active":
			state = "active"
		case "upcoming", "inactive":
			state = "inactive"
		default:
			number, _ := strconv.ParseFloat(fmt.Sprint(step), 64)
			switch {
			case fmt.Sprint(step) == currentText:
				state = "active"
			case number < currentNumber:
				state = "completed"
			default:
				state = "inactive"
			}
		}
		steps = append(steps, Step{
			Index:       index,
			Step:        step,
			State:       state,
			Label:       valueOr(item["label"], "Step "+strconv.Itoa(index)),
			Href:        item["href"],
			Description: item["description"],
			Linked:      filled(item["href"]) && state == "completed",
			Last:        index == list.Len(),
		})
	}

	return steps
}

func valueOr(value, fallback any) any {
	if value == nil {
		return fallback
	}

	return value
}

// editorButton reports whether the editor shows the toolbar button name: its
// own option wins, then the Buttons list, which can use camel or kebab case.
func editorButton(data any, name string) bool {
	options := toMap(data)
	if value, ok := options[strings.ToUpper(name[:1])+name[1:]]; ok && value != nil {
		return filled(value)
	}
	buttons, ok := options["Buttons"]
	if !ok || buttons == nil {
		return true
	}
	kebab := regexp.MustCompile(`[A-Z]`).ReplaceAllStringFunc(name, func(c string) string { return "-" + strings.ToLower(c) })
	list := reflect.ValueOf(buttons)
	if list.Kind() != reflect.Slice && list.Kind() != reflect.Array {
		return false
	}
	for i := range list.Len() {
		if button := fmt.Sprint(list.Index(i).Interface()); button == name || button == kebab {
			return true
		}
	}

	return false
}
