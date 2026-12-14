package rules

import (
	"strings"
	"testing"

	"github.com/teyamagu/runnlint/internal/message"
)

// Every pair of levels of the unquoted-string factors behaves as documented: a plain string in root vars, include.vars, an HTTP body,
// GraphQL variables, or a gRPC message is reported on its line; the same string in a header, exec.command, or desc is not;
// and a quoted string, a number, a boolean, null, or a value with ${...} is reported nowhere, whether it is a mapping value or a list element.
func TestUnquotedStringPairwise(t *testing.T) {
	factors := []factor{
		{"field", []string{"root-vars", "include-vars", "body", "graphql-variables", "grpc-message", "grpc-messages", "header", "exec-command", "desc"}},
		{"value", []string{"plain", "date", "template", "single", "double", "tagged", "number", "bool", "null", "env"}},
		{"nest", []string{"value", "list", "flow", "nested"}},
		{"steps", []string{"list", "map"}},
	}
	values := map[string]string{
		"plain": "book", "date": "2024-01-01", "template": "id-{{ vars.x }}",
		"single": "'book'", "double": `"book"`, "tagged": "!!str book", "number": "10", "bool": "true", "null": "null", "env": "${BOOK}",
	}
	reported := map[string]bool{"plain": true, "date": true, "template": true}
	data := map[string]bool{"root-vars": true, "include-vars": true, "body": true, "graphql-variables": true, "grpc-message": true, "grpc-messages": true}
	expected, unexpected := 0, 0
	runPairwise(t, factors, func(t *testing.T, p pick) {
		value := values[p["value"]]
		// item writes y with the value at the indent of pad, in the chosen nesting. MARK is on the value's line.
		item := func(pad string) string {
			switch p["nest"] {
			case "list":
				return pad + "y:\n" + pad + "  - " + value + " # MARK\n"
			case "flow":
				// } ends a flow element, so a template is written as a block value instead.
				if strings.Contains(value, "{") {
					return pad + "y: " + value + " # MARK\n"
				}
				return pad + "y: [" + value + "] # MARK\n"
			case "nested":
				return pad + "y:\n" + pad + "  z: " + value + " # MARK\n"
			default:
				return pad + "y: " + value + " # MARK\n"
			}
		}
		var b strings.Builder
		if p["field"] == "desc" {
			b.WriteString("desc: " + value + " # MARK\n")
		} else {
			b.WriteString("desc: 'd'\n")
		}
		b.WriteString("vars:\n  x: 1\n")
		if p["field"] == "root-vars" {
			b.WriteString(item("  "))
		}
		b.WriteString("runners:\n  req: https://example.com\n  greq: grpc://example.com:443\nsteps:\n")
		if p["steps"] == "list" {
			b.WriteString("  -\n")
		} else {
			b.WriteString("  first:\n")
		}
		switch p["field"] {
		case "include-vars":
			b.WriteString("    include:\n      path: child.yml\n      vars:\n" + item("        "))
		case "body":
			b.WriteString("    req:\n      /a:\n        post:\n          body:\n            application/json:\n" + item("              "))
		case "graphql-variables":
			b.WriteString("    req:\n      /a:\n        post:\n          body:\n            application/json:\n              query: query Q { a }\n              operationName: Q\n              variables:\n" + item("                "))
		case "grpc-message":
			b.WriteString("    greq:\n      example.Service/Hello:\n        message:\n" + item("          "))
		case "grpc-messages":
			b.WriteString("    greq:\n      example.Service/Hello:\n        messages:\n          - receive\n          -\n" + item("            "))
		case "header":
			b.WriteString("    req:\n      /a:\n        post:\n          headers:\n            y: " + value + " # MARK\n          body:\n            application/json: null\n")
		case "exec-command":
			b.WriteString("    exec:\n      command: " + value + " # MARK\n")
		default:
			b.WriteString("    test: 'true'\n")
		}
		src := b.String()
		found := lintUnquoted(t, src)
		if !data[p["field"]] || !reported[p["value"]] {
			unexpected++
			if len(found) != 0 {
				t.Fatalf("unexpected findings: %+v\n%s", found, src)
			}
			return
		}
		expected++
		line := strings.Count(src[:strings.Index(src, "MARK")], "\n") + 1
		if len(found) != 1 || found[0].Line != line || found[0].Match != message.English(message.StringUnquoted, `"`+value+`"`) {
			t.Fatalf("want one finding on line %d: %+v\n%s", line, found, src)
		}
	})
	if expected == 0 || unexpected == 0 {
		t.Fatalf("expected %d, unexpected %d: both must be covered", expected, unexpected)
	}
}
