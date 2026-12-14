package rules

import (
	"strings"

	"github.com/teyamagu/runnlint/internal/message"
	"github.com/teyamagu/runnlint/internal/runbook"
	"gopkg.in/yaml.v3"
)

func init() {
	register("unquoted-string", unquotedString)
}

// unquotedString reports a string written without quotes in data that a runbook passes to a test or a request:
// vars, include.vars, an HTTP body, and a gRPC message. Headers, paths, commands, labels, and other fields are not checked.
// runn reads the same value with or without quotes. The rule is about telling a string from a variable or an expression.
func unquotedString(c *Context) {
	scan := quoteScan{c: c, seen: map[*yaml.Node]struct{}{}}
	for _, b := range c.Books() {
		if vars, ok := b.Root.Get("vars"); ok {
			scan.check(vars)
		}
		for i := range b.Steps {
			for _, e := range b.Steps[i].Value.Map {
				switch {
				case e.Key == "include":
					if vars, ok := e.Value.Get("vars"); ok {
						scan.check(vars)
					}
				case !isStepKeyword(e.Key):
					scan.checkRequest(e.Value)
				}
			}
		}
	}
}

// quoteScan reports unquoted strings. seen holds reported nodes, because an alias or an inline include reaches the same node again.
type quoteScan struct {
	c    *Context
	seen map[*yaml.Node]struct{}
}

// checkRequest reads the data of a runner call: path > method > body for HTTP, and method > message or messages for gRPC.
func (q quoteScan) checkRequest(req runbook.Value) {
	for _, path := range req.Map {
		for _, e := range path.Value.Map {
			switch e.Key {
			case "message":
				q.check(e.Value)
			case "messages":
				for _, el := range e.Value.Seq {
					// A string element, receive or close, is an operation of runn, not data.
					if el.Kind != runbook.KindString {
						q.check(el)
					}
				}
			default:
				if body, ok := e.Value.Get("body"); ok {
					q.checkBody(body)
				}
			}
		}
	}
}

// checkBody reads a body, which maps a media type to its data.
// In a GraphQL request, query is a document and operationName names an operation in it, so they are skipped.
func (q quoteScan) checkBody(body runbook.Value) {
	for _, media := range body.Map {
		if !isGraphQLRequest(media.Value) {
			q.check(media.Value)
			continue
		}
		for _, e := range media.Value.Map {
			if e.Key != "query" && e.Key != "operationName" {
				q.check(e.Value)
			}
		}
	}
}

// isGraphQLRequest reports whether v has a query that is a GraphQL document. A document always has a selection set in { }.
// The { of a {{ }} template does not count.
func isGraphQLRequest(v runbook.Value) bool {
	query, ok := v.Get("query")
	if !ok || query.Kind != runbook.KindString {
		return false
	}
	plain, ok := outsideTemplates(query.String)
	return ok && strings.Contains(plain, "{")
}

func (q quoteScan) check(v runbook.Value) {
	switch v.Kind {
	case runbook.KindString:
		if !isUnquoted(v) {
			return
		}
		if _, ok := q.seen[v.Node]; ok {
			return
		}
		q.seen[v.Node] = struct{}{}
		q.c.Add(v.Node, message.StringUnquoted, v.Display())
	case runbook.KindSeq:
		for _, el := range v.Seq {
			q.check(el)
		}
	case runbook.KindMap:
		for _, e := range v.Map {
			q.check(e.Value)
		}
	}
}

// isUnquoted reports whether the string v is a plain scalar.
// An alias is not one; the value it refers to is checked where it is written. An explicit tag such as !!str already shows the type.
// runn expands ${...} before it reads the YAML, so quoting such a value can change its type.
func isUnquoted(v runbook.Value) bool {
	return v.Node != nil && v.Node.Kind == yaml.ScalarNode && v.Node.Style == 0 && !strings.Contains(v.String, "${")
}
