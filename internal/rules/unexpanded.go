package rules

import (
	"strings"

	"github.com/teyamagu/runnlint/internal/message"
	"github.com/teyamagu/runnlint/internal/runbook"
)

func init() {
	register("unexpanded-ref", unexpandedRef)
}

// unexpandedRoots are the store keys that a reference outside {{ }} most likely meant to read.
// included, env, cookies, params, nodes, runn, and i are left out because they also appear as ordinary words or names.
var unexpandedRoots = []string{"vars", "steps", "current", "previous", "parent", "needs"}

// fileExts are extensions that make a token such as vars.yml a file name, not a reference.
var fileExts = map[string]struct{}{
	"yml": {}, "yaml": {}, "json": {}, "jsonl": {}, "csv": {}, "tsv": {}, "txt": {}, "sql": {},
	"proto": {}, "md": {}, "xml": {}, "html": {}, "js": {}, "ts": {}, "sh": {}, "go": {}, "py": {},
	"rb": {}, "png": {}, "jpg": {}, "jpeg": {}, "gif": {}, "pdf": {}, "zip": {}, "env": {},
	"toml": {}, "ini": {}, "log": {}, "pem": {}, "crt": {}, "key": {},
}

// unexpandedRef reports a reference such as vars.x written outside {{ }} in a value that runn expands as a template.
// runn evaluates only test, if, bind, dump, loop.until, and loop.count as expressions. Other values, such as a request body,
// headers, a path key, exec.command, and include.vars, expand only the inside of {{ }}. A reference outside it is passed on as the literal string.
// A faker call such as faker.UUID() is reported the same way.
// A name bound by an earlier step is read without a prefix, so a step value is also checked for that name as the whole value or followed by a member.
func unexpandedRef(c *Context) {
	for _, b := range c.Books() {
		root := refScan{roots: unexpandedRoots}
		for _, e := range b.Root.Map {
			switch e.Key {
			case "steps", "desc", "labels", "if", "loop", "skipTest", "force":
				// steps are read per step below. The others are text, labels, expressions, or flags.
				continue
			}
			root.check(c, e.Value)
		}
		bound := boundNames(b)
		scans := bindScans(b, bound)
		for i := range b.Steps {
			scan := scans[i]
			for _, e := range b.Steps[i].Value.Map {
				switch e.Key {
				case "desc", "if", "test", "bind", "loop":
					// Text or expressions.
				case "dump":
					// A string dump and dump.expr are expressions. dump.out is a template.
					if e.Value.Kind == runbook.KindMap {
						if out, ok := e.Value.Get("out"); ok {
							scan.check(c, out)
						}
					}
				case "include":
					scan.checkInclude(c, e.Value)
				default:
					scan.check(c, e.Value)
				}
			}
		}
	}
}

// boundNames returns, per step index, the names that step binds. A key such as a.b or a[0] assigns into a, so it counts as a.
func boundNames(b *runbook.Book) map[int][]string {
	out := map[int][]string{}
	for _, step := range b.Steps {
		bind, ok := step.Value.Get("bind")
		if !ok || bind.Kind != runbook.KindMap {
			continue
		}
		for _, e := range bind.Map {
			switch {
			case bindIdentRe.MatchString(e.Key):
				out[step.Index] = append(out[step.Index], e.Key)
			case bindRootRe.MatchString(e.Key):
				out[step.Index] = append(out[step.Index], bindRootRe.FindStringSubmatch(e.Key)[1])
			}
		}
	}
	return out
}

// bindScans returns the bound names visible to each step.
// Ordinary steps share one set that grows in file order. A step's own bind runs after its request, so it is added after that step.
// A defer step sees every ordinary bind and the binds of later defer steps, which run before it.
// A book whose step indexes are not their positions keeps the per-step walk.
func bindScans(b *runbook.Book, bound map[int][]string) []refScan {
	scans := make([]refScan, len(b.Steps))
	if !indexesMatchPosition(b) {
		for i := range b.Steps {
			scans[i] = stepScan(b, &b.Steps[i], bound)
		}
		return scans
	}
	cur := newBindScan()
	var deferred []int
	for i := range b.Steps {
		if b.Steps[i].Defer {
			deferred = append(deferred, i)
			continue
		}
		scans[i] = cur
		cur = cur.withBinds(bound[i])
	}
	if len(deferred) == 0 {
		return scans
	}
	names, starts := laterDeferBinds(deferred, bound, cur.binds)
	for di, i := range deferred {
		start := len(names)
		if di+1 < len(starts) {
			start = starts[di+1]
		}
		scans[i] = cur.withBinds(names[start:])
	}
	return scans
}

func indexesMatchPosition(b *runbook.Book) bool {
	for i := range b.Steps {
		if b.Steps[i].Index != i {
			return false
		}
	}
	return true
}

func newBindScan() refScan {
	return refScan{roots: append([]string(nil), unexpandedRoots...), binds: map[string]struct{}{}}
}

// withBinds returns a scan that also contains names not already bound. The receiver is left unchanged.
func (r refScan) withBinds(names []string) refScan {
	var roots []string
	binds := r.binds
	for _, name := range names {
		if _, ok := binds[name]; ok {
			continue
		}
		if roots == nil {
			roots = append([]string(nil), r.roots...)
			binds = make(map[string]struct{}, len(r.binds)+len(names))
			for k := range r.binds {
				binds[k] = struct{}{}
			}
		}
		binds[name] = struct{}{}
		roots = append(roots, name)
	}
	if roots == nil {
		return r
	}
	return refScan{roots: roots, binds: binds}
}

// laterDeferBinds lists bind names of each defer step, in file order.
// starts[i] is the index of the first name introduced by deferred[i].
// Names already bound by an ordinary step are omitted. A name bound by several defer steps is kept on each of those steps, so an earlier defer still sees it on a later defer. Later defer steps run first.
func laterDeferBinds(deferred []int, bound map[int][]string, seen map[string]struct{}) (names []string, starts []int) {
	starts = make([]int, len(deferred))
	for di, i := range deferred {
		starts[di] = len(names)
		added := map[string]struct{}{}
		for _, name := range bound[i] {
			if _, ok := seen[name]; ok {
				continue
			}
			if _, ok := added[name]; ok {
				continue
			}
			added[name] = struct{}{}
			names = append(names, name)
		}
	}
	return names, starts
}

// stepScan adds the names bound by steps that run before step. A step's own bind runs after its request, so it is not added.
func stepScan(b *runbook.Book, step *runbook.Step, bound map[int][]string) refScan {
	scan := refScan{roots: append([]string(nil), unexpandedRoots...), binds: map[string]struct{}{}}
	for _, other := range b.Steps {
		if other.Index == step.Index || !stepVisible(b, step, other.Index) {
			continue
		}
		for _, name := range bound[other.Index] {
			if _, ok := scan.binds[name]; ok {
				continue
			}
			scan.binds[name] = struct{}{}
			scan.roots = append(scan.roots, name)
		}
	}
	return scan
}

// refScan looks for references to roots outside {{ }}. binds are names that are also reported when they are the whole value.
type refScan struct {
	roots []string
	binds map[string]struct{}
}

// checkInclude reads path and vars of an include. An inline include with steps is read as its own runbook.
func (r refScan) checkInclude(c *Context, v runbook.Value) {
	if v.Kind != runbook.KindMap {
		r.check(c, v)
		return
	}
	if _, inline := v.Get("steps"); inline {
		return
	}
	for _, e := range v.Map {
		if e.Key == "skipTest" || e.Key == "force" {
			continue
		}
		r.check(c, e.Value)
	}
}

func (r refScan) check(c *Context, v runbook.Value) {
	switch v.Kind {
	case runbook.KindString:
		if ref, ok := r.findValue(v.String); ok {
			c.Add(v.Node, message.RefUnexpanded, ref)
		}
	case runbook.KindSeq:
		for _, el := range v.Seq {
			r.check(c, el)
		}
	case runbook.KindMap:
		for _, e := range v.Map {
			// runn expands {{ }} in mapping keys too, such as an HTTP path or a body field name.
			// A key equal to a bound name is a field name, so only a member reference is looked for in a key.
			if e.KeyNode != nil {
				if ref, ok := r.find(e.Key); ok {
					c.Add(e.KeyNode, message.RefUnexpanded, ref)
				}
			}
			r.check(c, e.Value)
		}
	}
}

// unexpandedRefIn returns the first reference in s to vars, steps, current, previous, parent, or needs that is outside {{ }}.
func unexpandedRefIn(s string) (string, bool) {
	return refScan{roots: unexpandedRoots}.find(s)
}

// findValue returns the whole of s when it is a bound name, or else what find returns.
func (r refScan) findValue(s string) (string, bool) {
	if _, ok := r.binds[strings.TrimSpace(s)]; ok {
		return strings.TrimSpace(s), true
	}
	return r.find(s)
}

// find returns the first reference in s that is outside {{ }}.
// A string whose {{ is not closed is left to expr-syntax.
func (r refScan) find(s string) (string, bool) {
	if !strings.Contains(s, ".") && !strings.Contains(s, "[") {
		return "", false
	}
	plain, ok := outsideTemplates(s)
	if !ok {
		return "", false
	}
	for i := 0; i < len(plain); i++ {
		if i > 0 && !refBoundary(plain[i-1]) {
			continue
		}
		if call, ok := fakerCallAt(plain[i:]); ok {
			return call, true
		}
		root := refRootAt(plain, i, r.roots)
		if root == "" {
			continue
		}
		raw := refToken(plain[i:])
		if strings.Contains(raw, "@") {
			// An e-mail address such as parent.name@example.com.
			continue
		}
		ref := strings.TrimRight(cutAny(raw, "/:=&?!*+"), ".")
		if isFileName(ref, root) {
			continue
		}
		return ref, true
	}
	return "", false
}

// outsideTemplates replaces each {{ }} in s with a space. The second result is false when a {{ is not closed.
func outsideTemplates(s string) (string, bool) {
	if !strings.Contains(s, "{{") {
		return s, true
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if i+1 < len(s) && s[i] == '{' && s[i+1] == '{' {
			_, end, ok := scanTemplate(s, i+2)
			if !ok {
				return "", false
			}
			b.WriteByte(' ')
			i = end - 1
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String(), true
}

// refBoundary reports whether c can come right before a reference.
// A letter, digit, _, ., $, or - before it makes the text part of a longer name, a host, a jq path, or a shell variable.
func refBoundary(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return false
	case c == '_', c == '.', c == '$', c == '-':
		return false
	}
	return true
}

// refRootAt returns the root name when a reference such as vars.x, steps[0], or steps['a'] starts at s[i:].
func refRootAt(s string, i int, roots []string) string {
	for _, root := range roots {
		if !strings.HasPrefix(s[i:], root) {
			continue
		}
		j := i + len(root)
		if j+1 >= len(s) {
			continue
		}
		next := s[j+1]
		switch s[j] {
		case '.':
			if next == '_' || next >= 'a' && next <= 'z' || next >= 'A' && next <= 'Z' {
				return root
			}
		case '[':
			if next >= '0' && next <= '9' || next == '\'' || next == '"' {
				return root
			}
		}
		continue
	}
	return ""
}

// fakerCallAt returns the call without its arguments, such as faker.UUID(), when s starts with a call of a faker method.
// faker is also an ordinary word, so a name without ( and a lower-case name such as faker.example are not calls.
func fakerCallAt(s string) (string, bool) {
	const prefix = "faker."
	if !strings.HasPrefix(s, prefix) {
		return "", false
	}
	j := len(prefix)
	if j >= len(s) || s[j] < 'A' || s[j] > 'Z' {
		return "", false
	}
	for j < len(s) && (s[j] >= 'a' && s[j] <= 'z' || s[j] >= 'A' && s[j] <= 'Z' || s[j] >= '0' && s[j] <= '9') {
		j++
	}
	if j >= len(s) || s[j] != '(' {
		return "", false
	}
	return s[:j] + "()", true
}

// refToken returns s up to a space, a quote, or a delimiter that cannot be part of a reference.
// Inside [ ], such as steps['a b'], spaces and quotes belong to the reference.
func refToken(s string) string {
	depth := 0
	for j := 0; j < len(s); j++ {
		switch s[j] {
		case '[':
			depth++
			continue
		case ']':
			if depth > 0 {
				depth--
			}
			continue
		}
		if depth > 0 {
			continue
		}
		switch s[j] {
		case ' ', '\t', '\n', '\r', '"', '\'', '`', ',', ';', '(', ')', '<', '>', '|':
			return s[:j]
		}
	}
	return s
}

func cutAny(s, chars string) string {
	if i := strings.IndexAny(s, chars); i >= 0 {
		return s[:i]
	}
	return s
}

// isFileName reports whether ref is a file name such as vars.yml or steps.json.
func isFileName(ref, root string) bool {
	rest := strings.TrimPrefix(ref, root+".")
	if rest == ref || strings.ContainsAny(rest, ".[") {
		return false
	}
	_, ok := fileExts[strings.ToLower(rest)]
	return ok
}
