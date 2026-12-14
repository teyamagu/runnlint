package rules

import (
	"strings"
	"testing"

	"github.com/teyamagu/runnlint/internal/finding"
	"github.com/teyamagu/runnlint/internal/message"
)

// lintUnquoted lints with the default rules and unquoted-string set to warning, the same overlay a project writes in .runnlint-runn.yaml.
func lintUnquoted(t *testing.T, src string) []finding.Finding {
	t.Helper()
	return findRule(lintConfig(t, "version: 1\nrules:\n  - id: unquoted-string\n    severity: warning\n", src), "unquoted-string")
}

// unquotedLines returns the lines of found, and fails when two findings share a line.
func unquotedLines(t *testing.T, found []finding.Finding) map[int]string {
	t.Helper()
	out := map[int]string{}
	for _, f := range found {
		if _, ok := out[f.Line]; ok {
			t.Fatalf("two findings on line %d: %+v", f.Line, found)
		}
		out[f.Line] = f.Message
	}
	return out
}

func wantUnquoted(t *testing.T, src string, want map[int]string) {
	t.Helper()
	got := unquotedLines(t, lintUnquoted(t, src))
	for line, value := range want {
		if got[line] != message.Text(message.JA, message.StringUnquoted, value) {
			t.Errorf("line %d: got %q, want the finding for %s", line, got[line], value)
		}
		delete(got, line)
	}
	if len(got) != 0 {
		t.Errorf("unexpected findings: %v", got)
	}
}

// unquoted-string is off by default, so a runbook with an unquoted string reports nothing until the rule is enabled.
func TestUnquotedStringIsOffByDefault(t *testing.T) {
	src := "desc: d\nvars:\n  status: active\nsteps:\n  - test: vars.status == 'active'\n"
	if found := findRule(lint(t, src), "unquoted-string"); len(found) != 0 {
		t.Fatalf("unexpected findings: %+v", found)
	}
	wantUnquoted(t, src, map[int]string{3: `"active"`})
}

// An unquoted string in root vars, include.vars, an HTTP body, or a gRPC message is reported on that value's line, at any depth.
// Text fields, headers, paths, commands, labels, runners, and expressions are not data passed to a test, so they are not reported.
func TestUnquotedStringScope(t *testing.T) {
	wantUnquoted(t, `
desc: plain text
labels:
  - smoke
vars:
  status: active
  nested:
    list:
      - first
      - 'second'
runners:
  req: https://example.com
  greq: grpc://example.com:443
steps:
  create:
    desc: plain text
    if: vars.status == 'active'
    req:
      /items:
        post:
          headers:
            X-Kind: plain
          body:
            application/json:
              kind: book
              tags: [new, 'used']
    bind:
      created: current.res.body
  upload:
    req:
      /files:
        post:
          body:
            multipart/form-data:
              file: ./a.pdf
  hello:
    greq:
      example.Service/Hello:
        headers:
          authentication: token
        message:
          name: alice
  stream:
    greq:
      example.Service/Stream:
        messages:
          - name: bob
          - receive
          - close
  child:
    include:
      path: child.yml
      vars:
        role: admin
  run:
    exec:
      command: echo hello
    test: current.exit_code == 0
`, map[int]string{
		6:  `"active"`,
		9:  `"first"`,
		25: `"book"`,
		26: `"new"`,
		35: `"./a.pdf"`,
		42: `"alice"`,
		47: `"bob"`,
		54: `"admin"`,
	})
}

// Numbers, booleans, null, quoted strings, block scalars, and an explicit tag already show their type, so they are not reported.
// A value with ${...} is not reported, because runn expands it before reading the YAML and quoting it can change its type.
// A date is reported: runn reads it as a string whether or not it is quoted.
func TestUnquotedStringValues(t *testing.T) {
	wantUnquoted(t, `
desc: d
vars:
  int: 10000
  float: 1.5
  bool: true
  nil: null
  tilde: ~
  empty:
  single: 'a'
  double: "a"
  literal: |
    a b
  folded: >-
    a b
  tagged: !!str a
  env: ${TOKEN}
  env_default: ${TOKEN:-abc}
  env_inside: id-${TOKEN}
  reference: '{{ vars.single }}'
  list: []
  map: {}
  date: 2024-01-01
  template: id-{{ vars.int }}
steps:
  - test: 'true'
`, map[int]string{
		23: `"2024-01-01"`,
		24: `"id-{{ vars.int }}"`,
	})
}

// In a GraphQL request body, query is a document and operationName names an operation in it, so neither is reported. variables are.
// A body whose query is not a GraphQL document is ordinary data, so its query is reported.
func TestUnquotedStringGraphQL(t *testing.T) {
	wantUnquoted(t, `
desc: d
runners:
  req: https://example.com
steps:
  - req:
      /graphql:
        post:
          body:
            application/json:
              operationName: Items
              query: query Items($kind:Kind!) { items(kind:$kind) { id } }
              variables:
                kind: BOOK
  - req:
      /search:
        post:
          body:
            application/json:
              operationName: search
              query: book
`, map[int]string{
		14: `"BOOK"`,
		20: `"search"`,
		21: `"book"`,
	})
}

// A value shared by an anchor is reported once, on the line that writes it, however many aliases or merges refer to it.
func TestUnquotedStringAliasOnce(t *testing.T) {
	wantUnquoted(t, `
desc: d
vars:
  base: &base
    kind: book
  copy: *base
  merged:
    <<: *base
    state: new
  word: &word plain
  again: *word
steps:
  - test: 'true'
`, map[int]string{
		5:  `"book"`,
		9:  `"new"`,
		10: `"plain"`,
	})
}

// The vars and the requests of an inline include are checked once, like those of any other runbook.
func TestUnquotedStringInlineInclude(t *testing.T) {
	wantUnquoted(t, `
desc: d
runners:
  req: https://example.com
steps:
  - include:
      vars:
        role: admin
      steps:
        - req:
            /items:
              post:
                body:
                  application/json:
                    kind: book
`, map[int]string{
		8:  `"admin"`,
		15: `"book"`,
	})
}

// "# runnlint disable-line" stops unquoted-string on that line.
func TestUnquotedStringSuppressed(t *testing.T) {
	wantUnquoted(t, `
desc: d
vars:
  a: x # runnlint disable-line rule:unquoted-string -- fixed by the caller
steps:
  - test: 'true'
`, nil)
}

// The sentence is shown in the language of the config and matched in English.
func TestUnquotedStringMessage(t *testing.T) {
	src := "desc: d\nvars:\n  status: active\nsteps:\n  - test: 'true'\n"
	found := lintUnquoted(t, src)
	if len(found) != 1 || found[0].Severity != finding.Warning || found[0].Column != 11 {
		t.Fatalf("unexpected findings: %+v", found)
	}
	if !strings.Contains(found[0].Match, `"active" is a string without quotes`) {
		t.Fatalf("unexpected match: %q", found[0].Match)
	}
}
