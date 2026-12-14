# Rules file

[日本語](../ja/configuration.md)

These are the settings runnlint uses when it checks a runbook. They are written in YAML.

## Discovery

When `-c` / `--config` is absent, runnlint walks from the current directory toward the parent and, in each directory, uses the first file it finds in this order.

1. `.runnlint-runn.yaml`
2. `.runnlint-runn.yml`

A file that is found is not skipped. If its shape is wrong, runnlint fails with exit code `2`. A wrong shape includes an unknown top-level key, a wrong type, a `version` other than `1`, and YAML that cannot be read. An unknown key below the top level, such as inside a `rules` entry, is treated as a typo: runnlint prints `warning:` and still loads the file.

A file passed with `--config` is loaded with a `warning:` even when it has unknown keys or a `version` other than `1`.

If nothing is found, runnlint uses the default embedded in the binary. The contents can be printed with:

```console
runnlint --print-config
runnlint --list-rules
```

`--list-rules` prints the loaded `id`, `severity`, and kind (`builtin:name` or `check`).

## Top level

```yaml
version: 1
extends: default
language: ja

ignore:
  - examples/bad
  - vendor/**

yamllint:
  enabled: true
  bin: yamllint
  missing: warning
  # config: .yamllint.yaml

rules:
  - id: var-ref
    severity: warning
    options:
      ignore:
        - token
```

| Field | Meaning |
| --- | --- |
| `version` | The rules-file version. Only `1` is accepted now. Omitting it leaves `1` after inheritance. A value other than `1` is handled as described under Discovery. |
| `language` | Display language for problems, load errors, and `-h`. `ja` or `en`. Omitting it means Japanese. `--lang` overrides this field. Any other value exits with code `2`. Display prints only the selected language. Built-in problems written to a baseline are English regardless of this setting. |
| `extends` | `default`, or omitting the field, inherits the default. `none` (case-insensitive) does not inherit. |
| `ignore` | Paths to skip during a directory walk. It does not apply when a file is passed as a command argument. Specifying it appends to the default list. Omitting the key keeps the default. |
| `yamllint` | Where general YAML checks are delegated. Only the fields that are written are overridden. |
| `rules` | The rule list. The same `id` is merged. An unknown `id` is appended. |

## Inheritance

The usual way to write a config is to keep the default rules and change only some of them.

Entries with the same `id` overlay by these rules.

- Writing `severity` replaces that value.
- Writing `message` replaces that string. A built-in rule produces its own problem text, so `message` applies only to declarative rules.
- `options` is overridden per key. List contents are not concatenated.
- Writing `check` and not writing `uses` removes the built-in implementation and replaces it with a declarative rule.
- Writing `uses` replaces the rule with that built-in implementation. If `check` is not written at the same time, the existing `check` is removed.

Writing the same `id` more than once in one file is not an error. The later entry overlays the earlier one by the same rules. With `extends: none` there is no merge, and two entries with the same `id` fail to load.

An entry that omits `severity` becomes `error` before the merge. To add only `options` to a rule whose default is `warning`, write `severity` as well. Omitting it raises the rule to `error`.

```yaml
rules:
  - id: var-ref
    severity: warning
    options:
      ignore:
        - token
```

To stop a rule, write `severity: off` on that `id`. An `off` rule needs neither `uses` nor `check`.

```yaml
rules:
  - id: var-ref
    severity: off
```

## ignore

These are the paths, among the files collected by walking a directory, that are not checked. A pattern may be a directory or a file path.

Patterns are consulted only when the argument is a directory. A file written as an argument is checked even when it matches a pattern.

| Form | Example |
| --- | --- |
| File path | `examples/fixtures/openapi.yml` is a file whose walked path equals this. `examples/valid/openapi.yml` does not match this pattern |
| Directory | `examples/bad` or `vendor` is that path and everything under it. `vendor` contains no `/`, so it also matches a file whose base name is `vendor` |
| Base name | `openapi.yml` matches a file whose base name is `openapi.yml`, in any directory |
| `*` and `?` | `*.gen.yml` also matches the base name. `dir/*.yml` is only the files directly under `dir`. `*` and `?` do not cross a directory separator |
| `**` | `vendor/**` is a file whose walked path is under `vendor/`. It crosses intermediate directories. It does not match `other/vendor/a.yml`. `**/` stands for zero or more whole directories, so `*` and `?` after it stay inside one segment: `a/**/?.yml` matches `a/c.yml` and `a/x/c.yml` but not `a/x/cc.yml` |

`.git`, `vendor`, and `node_modules` are not descended into even when `ignore` is absent. They are not read as include referrers either.

A file excluded from checking by `ignore` is still read as an include referrer. The scope is under "Scope of included-unreferenced".

## yamllint

These are the settings for passing general YAML checks to the external yamllint command.

| Field | Meaning |
| --- | --- |
| `enabled` | `true` or `false`. Enabled when omitted. |
| `bin` | Executable name. `yamllint` when omitted. |
| `config` | yamllint's own config file. A relative path is resolved from the directory that contains the rules file. |
| `missing` | Severity when the command is absent. `error`, `warning`, `info`, or `off`. `warning` when omitted. |

When `config` is not written, runnlint passes a built-in config loosened for runbooks. It is printed with `runnlint --print-yamllint-config`. Even with `extends: none`, leaving `bin` and `missing` empty makes them `yamllint` and `warning`. yamllint stops when `enabled: false` is set.

A problem's rule ID is the yamllint rule name with a prefix, such as `yamllint/trailing-spaces`. Pass `--no-yamllint` to skip it for one run.

## Fields common to every rule

They are written both when changing a built-in severity and when adding a rule in YAML alone.

```yaml
rules:
  - id: no-plain-password
    severity: error
    message: "vars.password must reference ${VAR}"
    check:
      select: vars.password
      matches: '^\$\{.+\}$'
```

| Field | Meaning |
| --- | --- |
| `id` | The name printed in a problem. Unique within the config. |
| `uses` | The built-in implementation name. It may differ from `id`. |
| `severity` | `error`, `warning`, `info`, or `off`. `error` when omitted. |
| `message` | The problem text of a declarative rule. |
| `files` | An array of patterns for the files this rule applies to. When omitted, the rule applies to every file. |
| `check` | The condition of a declarative rule. It cannot be written together with `uses`. |
| `options` | Extra settings passed to a built-in implementation. |

Other than `off`, either `uses` or `check` is required. `check.select` cannot be empty. An unknown `uses` fails before the run, and the exit code is `2`.

### files

When `files` is written, the rule applies only to files that match one of the patterns. It works for built-in rules (`uses`) and declarative rules (`check`) alike. Writing only `files` on an inherited rule narrows that rule.

```yaml
rules:
  - id: integrations-only-include
    severity: error
    files: ['integrations/**']
    check:
      select: 'steps.*'
      where:
        - path: include
          exists: false
      forbid: true
  - id: require-desc
    files: ['books/**']
```

Patterns are matched the same way as `ignore`: against the walked path (slash-separated) and its base name, and a pattern that contains `**` only against the walked path. There is one difference. `ignore` is consulted only when the argument is a directory, while `files` is also consulted for a file passed as an argument. `runnlint integrations/a.yml` applies the `integrations/**` rules. The walked path starts from the argument directory, so it is `integrations/a.yml` for `runnlint .` and `books/integrations/a.yml` for `runnlint books`. `files: []` and a blank pattern fail when the config is loaded.

## Built-in rules

Names that can be written in `uses`, their initial severity, and the problem. The usual change is to keep `id` equal to that name and change only `severity`.

| uses | Default | Problem |
| --- | --- | --- |
| `duplicate-key` | error | The same key is written twice in one mapping |
| `unknown-key` | error | A top-level key is not a runbook field, does not start with `x-`, and is not `<<` |
| `book-shape` | error | A field directly under the runbook does not have the shape runn accepts |
| `require-steps` | error | There is no step to run |
| `label-format` | error | A label is empty, or contains whitespace or one of `!+=|.*%^?><`. A non-string also uses this id |
| `runner-reserved` | error | A runner name uses a reserved word such as `test` or `exec` |
| `runner-config` | error | The runner kind is unknown, or that kind's settings do not have the shape runn accepts |
| `runner-defined` | error | A step calls a runner that is not defined |
| `step-shape` | error | One step does not decide exactly one action to run. A wrong shape on a value attached to a step, such as `if` or `dump`, also uses this id |
| `http-request` | error | An HTTP call does not have the shape runn accepts |
| `grpc-request` | error | A gRPC call does not have the shape runn accepts |
| `db-request` | error | A DB step has no SQL to run. A wrong shape for `trace` also uses this id |
| `exec-request` | error | exec has no command to run, or an accompanying field has the wrong shape |
| `ssh-request` | error | An SSH step contains something other than `command`, or has no `command` |
| `cdp-request` | error | Browser `actions` are not a valid runn operation |
| `agent-request` | error | An agent prompt is missing, or has the wrong shape |
| `include-request` | error | include does not decide exactly one runbook to load |
| `include-path` | warning | The file referenced by include does not exist |
| `needs-path` | warning | The file referenced by `needs` does not exist |
| `local-path` | warning | A file a runner references, such as a certificate or proto, does not exist |
| `expr-syntax` | error | An expression in `{{ }}`, `test`, or a similar field cannot be parsed as an expression |
| `expr-braces` | warning | A field that is read as an expression is wrapped in `{{ }}` |
| `unexpanded-ref` | warning | A reference such as `vars.`, `steps.`, or a name bound by an earlier step is written outside `{{ }}` in a value that runn expands only inside `{{ }}`, such as a request body, headers, an HTTP path, `exec`'s `command`, or `include.vars`. runn does not expand it and sends the literal string. The scope is in "Scope of unexpanded-ref" |
| `unquoted-string` | off | A string without quotes is in `vars`, `include.vars`, an HTTP body, or a gRPC `message`. The scope is in "Scope of unquoted-string". It is not checked by default |
| `expr-sharp-comment` | info | An expression such as `test`, `if`, `until`, or `bind` has a `#` comment outside brackets. runn strips it but warns "`#` comment is deprecated. Use `//` instead." A `#` inside a string literal or the closure `#` inside `( )` or `{ }` is not reported. The inside of `{{ }}` is not inspected |
| `step-ref` | error | An array step is referenced by name, a named step is referenced by index, or a step that has not run yet is referenced |
| `var-ref` | warning | A variable that is not in `vars` is referenced |
| `loop-index` | warning | The index `i` is used outside `loop` |
| `previous-step` | warning | `previous` is used where there is no previous step |
| `defer-experimental` | info | `defer` is experimental |
| `unused-runner` | warning | A runner defined in `runners` or `runner:` is not called by any step. A runner called by a step inside an inline include counts as used. Reserved names are left to `runner-reserved` |
| `unused-bind` | warning | A name given by `bind` is read neither by this file's expressions nor by any file that includes or needs this runbook. See "Scope of unused-bind" |
| `require-test-step` | off | A runbook that can run on its own has no step with only `test`. A `test` on a request checks one response; a step with only `test` names what the scenario verifies. Runbooks whose top-level `if` requires `included` are verified by their caller and are not reported. Runbooks without steps are left to `require-steps`. It is not checked by default |
| `included-unreferenced` | warning | A runbook that runs only when included is not included from anywhere |
| `unused-suppression` | warning | A `# runnlint disable-line` comment stopped no problem from being reported |

```yaml
rules:
  - id: require-test-step
    severity: info
  - id: unquoted-string
    severity: warning
```

The built-in rules that read `options` are `var-ref` and `http-request`.

```yaml
rules:
  - id: var-ref
    severity: warning
    options:
      ignore:
        - token
```

`ignore` is an array of strings. A name written here is not warned about when it is absent from both `vars` and `parent.vars`. Use it for variables passed from the CLI.

A variable passed from an including runbook counts even when it is not in `ignore`. Before linting, runnlint collects includes from the walked directory, `--include-root`, and argument files (the same scope as `included-unreferenced`).

- When an including runbook is found, a variable that any including runbook passes in `include.vars` is treated as defined. When `include.vars` is not a mapping and its contents are unknown, that file's `vars` are not checked. `parent.vars` is not checked either, because it differs per including runbook.
- An include whose path contains `{{ }}` or `${...}` only adds `include.vars` as variables that might be passed to a file that might be the target. It is not treated as a found including runbook.
- An `if: included` runbook at the top level whose including runbook is not found does not have its `vars` checked, even when the file is passed alone. It is assumed to run by being included.
- Every other runbook still looks only at that runbook's `vars`.

`http-request` reads `options.require-leading-slash`. Setting it to `true` makes a path that starts with neither `/` nor `://` (such as `graphql`) a warning under this id. runn joins the endpoint and the path, so this path is not a failure by default.

```yaml
rules:
  - id: http-request
    severity: error
    options:
      require-leading-slash: true
```

### Expressions and step references

`expr-syntax` looks inside `{{ }}` and at `test`, `if`, `until`, and `bind`. `{{ }}` is inspected not only in mapping values but also in keys, such as an HTTP path or a body field name, because runn expands keys too. Before checking, it expands `${...}` in the value and removes a `#` outside parentheses through the end of the line as a comment. `{{` inside a `test` or `bind` expression is not a template. `bind` accepts a string, a mapping, an array, or a number, and checks strings inside it as expressions.

For `test` and `bind`, `expr-braces` is reported only when the whole value is `{{ }}`. `{{` inside a string is not looked at.

In `step-ref`, a step may reference itself.

### Scope of unexpanded-ref

runn evaluates `test`, `if`, `bind`, `dump` (a string and `dump.expr`), and `loop`'s `until` and `count` as expressions. Other values expand only the inside of `{{ }}`. For example, the `username` below is passed as the string `vars.username`, not as the variable's value.

```yaml
- include:
    path: child.yml
    vars:
      username: vars.username        # the string "vars.username" is passed
      # write username: '{{ vars.username }}'
```

This rule reports a reference to `vars`, `steps`, `current`, `previous`, `parent`, or `needs` outside `{{ }}` in values and mapping keys, except expression fields, `desc`, `labels`, and include's `skipTest` and `force`. A reference is the name followed by `.` and a letter or `_`, or by `[` and a digit or a quote. The following are not references.

- Text right after a letter, a digit, `_`, `.`, `$`, or `-`. These are host names (`api.vars.example.com`), jq paths (`.vars.x`), and shell variables (`$vars.x`)
- A file name followed only by an extension, such as `vars.yml` or `steps.json`
- An e-mail address, which contains `@`
- A string whose `{{` is not closed. `expr-syntax` reports it

Other names such as `included`, `env`, and `cookies` are not looked at, because they are also written as ordinary words.

A faker call such as `faker.UUID()` outside `{{ }}` is reported too, because it is not called and is passed as the literal string. Only `faker.` followed by an upper-case letter and a name with `(` after it is looked at. `faker.UUID` and `faker.example.com` are not reported.

A name set by `bind` is read without a prefix, as in `{{ example }}`. This rule also reports a name bound by an earlier step that is written outside `{{ }}`. When an earlier step binds as below, values in later steps are treated as in the table.

```yaml
- bind:
    example: current.res.body.example
    user: current.res.body.user
```

| Value written | Reported | Why |
| --- | --- | --- |
| `example` | yes | The value is only the name, with nothing before or after it |
| `user.id` | yes | `.id` comes right after the name |
| `user[0]` | yes | `[0]` comes right after the name |
| `echo user.id` | yes | Even inside text, `.id` comes right after the name |
| `Bearer example` | no | The name stands alone inside text and cannot be told apart from an ordinary word |
| `{{ example }}` | no | It is wrapped in `{{ }}` |

Bind names are not looked at in the following places.

- The step that binds the name, and steps that run before it. The name has no value yet. Which step runs first is decided the same way as `step-ref`, including `defer`
- Root `vars` and `runners`. They are read before any step
- Mapping keys. `example:` is taken as a field name

### Scope of unquoted-string

Next to `'{{ vars.status }}'`, a string without quotes such as `active` is hard to tell from a variable. This rule reports strings without quotes in the data passed to a test or a request. Adding quotes does not change the value runn reads.

```yaml
vars:
  status: active                  # reported
  kind: 'book'                    # not reported
  date: 2024-01-01                # reported. runn reads a date as a string
  limit: 100                      # not reported. A number, a boolean, and null are not strings
  token: ${API_TOKEN}             # not reported
```

It looks at the values in the following places, including those inside mappings and sequences.

- Root `vars` and include's `vars`
- An HTTP body. When `query` is a GraphQL document, `query` and `operationName` are left out
- A gRPC `message` and `messages`. `receive` and `close` written as elements of `messages` are operations of runn and are left out

Headers, paths, `exec`'s `command`, `desc`, `labels`, `runners`, include's `path`, and mapping keys are not looked at. Expressions such as `test` and `bind` are not looked at either. Quotes inside an expression follow the expression's grammar.

The following values are not reported.

- A string in single or double quotes, a `|` or `>` block, and a value with an explicit type such as `!!str`
- A value that contains `${...}`. runn expands environment variables before it reads the YAML, so adding quotes can change the type
- An alias (`*name`). The value is reported once, on the line where the anchored value is written

### Scope of unused-bind

A name given by `bind` can be read by name in the same runbook, as `steps.<n>.<name>` or `previous.<name>` by a file that includes it, and as `needs.<name>.<bind>` by a file that lists it in `needs`. This rule treats a bind as read in the following cases. The rest is reported.

- Some expression in this file (`test`, `if`, `until`, `dump`, `bind` values, `{{ }}`) mentions the name as an identifier or a member name
- Some expression in a file that includes this file by a fixed path, that may include it by a path containing `{{ }}` or `${...}`, or that lists it in `needs` mentions the name. runn evaluates an `include.vars` value as an expression in the caller, so a value that parses as one counts even without `{{ }}`. Referrers are read in the same scope as "Scope of included-unreferenced"

It does not judge a runbook whose top-level `if` requires `included` when no file includes or needs it by a fixed path, because the caller may be outside the scanned files. It also does not judge when this file or any referrer has a value that does not parse as an expression. A bind key such as `a.b` or `a[0]` assigns into an existing `a`, so it counts as a reference to `a`, not as a new name.

### Scope of included-unreferenced

`if: included` means "run only when included". A runbook that is not included from anywhere does not run, and has been left behind. This rule looks at references from other files. The scope is:

- It judges only files found by walking a directory argument and files under `--include-root`. A file passed directly is not judged unless it is under `--include-root`.
- As referrers, it reads every YAML file in the walked directory and under `--include-root`. A file excluded from checking by `ignore` is still read as a referrer. A file passed directly is also a referrer.
- An include path is resolved, as in `include-path`, from the directory that contains the including file. `include: path`, `include.path`, and an include runner's `path` count as references.
- A path that contains `{{ }}` or `${...}` has an unknown value, so every file whose name ends with the text after the last dynamic part is counted as referenced. For `{{ vars.name }}.yml`, every `.yml` qualifies.
- An `if` expression that can be true on its own, such as `included || ...` or `!included`, is out of scope. `included && ...` is in scope, because it runs only when included.

When the including file is outside the walk, add the parent directory to `--include-root`.

```console
runnlint --include-root . books/payments
```

The default config also contains declarative rules. `require-desc` reports a missing `desc`, `no-debug` reports that `debug` is enabled, and `loop-until-with-test` reports a step that has both `loop.until` and `test`. `test` is evaluated on every iteration, so the step fails before the retry starts. These rules have no `uses`.

## Declarative rules

`check` selects runbook values and looks at conditions. No code is required.

```yaml
rules:
  - id: no-plain-password
    severity: error
    message: "{{ .path }} must reference ${VAR}"
    check:
      select: vars.password
      matches: '^\$\{.+\}$'
```

### select

It is dot-separated. `*` is each value of a mapping, or each element of a sequence, and descends exactly one level. `**` is zero or more levels of any kind. It descends through mapping values and sequence elements at any depth. `steps.*` means each step whether `steps` is a list or a map.

| select | What it means |
| --- | --- |
| `desc` | The top-level `desc` |
| `vars.password` | `password` under `vars` |
| `steps.*` | Each step |
| `steps.*.test` | `test` of each step |
| `steps.*.**.query` | `query` inside a step, under any runner name, path, or method |
| `vars.**` | Every scalar under `vars`, at any depth |
| `steps.*.req."/v1/{id}.json".get` | Follows the key `/v1/{id}.json`, which contains a dot, as one segment |

A `**` in the middle descends as many levels as needed until the following segment is found. Zero levels count, so `vars.**.flat` also matches `vars.flat`. A trailing `**` selects every scalar below. When the value itself is a scalar, it selects that scalar. Mappings and sequences themselves are not selected.

When a key contains a dot, wrap that segment in double quotes. A quoted segment is a literal key even when it is `*`, `**`, or `$`. `vars."*"` is the value of the key `*`. A quote that is not closed, or anything other than `.` right after a closing quote, fails when the config is loaded. A `"` inside the quotes cannot be escaped.

When a list element is selected, `key` is an index starting at `0`. When a map value is selected, `key` is the key name. `path` is a location such as `steps[0]` or `steps.login`. A key that contains a dot is also written in double quotes in `path`, as in `steps[0].req."/v1/{id}.json".get`.

### Conditions

Every written condition is applied, and any one that fails makes it a problem.

| Condition | When a problem is reported |
| --- | --- |
| `exists: true` | No value passes `where`. Other conditions are not looked at |
| `exists: false` | At least one value passes `where`. Other conditions are not looked at |
| `kind` | The value has another type. One of `mapping`, `sequence`, `string`, `number`, `bool`, or `null` is written. It is checked before the other conditions |
| `equals` | The value differs. `null` can be compared with YAML null |
| `not_equals` | The value is the same |
| `matches` | A string or number does not match the regular expression |
| `not_matches` | A string or number matches the regular expression |
| `key_matches` | The key does not match the regular expression |
| `key_not_matches` | The key matches the regular expression |
| `one_of` | The value equals none of the list |
| `min_len` | The string length, sequence length, or mapping size is smaller |
| `max_len` | The same, and it is larger |
| `forbid: true` | A value matches `where`. Other conditions are not looked at |

Regular expressions are Go RE2. A broken expression is reported at the runbook root.

`kind` fixes the type of the selected value. To forbid list-style `steps`, write `select: steps` with `kind: mapping`. When `steps` is absent nothing is selected, so nothing is reported. A missing `steps` is reported by `require-steps`. The built-in sentence for `kind` names the actual and the expected type, as in "value kind is sequence, not mapping". An unknown type name fails when the config is loaded.

```yaml
rules:
  - id: steps-must-be-map
    severity: error
    check:
      select: steps
      kind: mapping
```

`key_matches` and `key_not_matches` look at the key of the selected value. For a map's `steps.*` that is the step name. For a list's `steps.*` it is an index starting at `0`. The problem is placed on the key line. A list has no key node, so it is placed on the value line. The default rules have no step-name convention. A project that needs one writes it. Existing step names can be accepted with a baseline.

```yaml
rules:
  - id: step-name
    severity: warning
    message: "step name {{ .key }} does not match the convention"
    check:
      select: steps.*
      key_matches: '^[a-z][a-z0-9-]*$'
```

`where` narrows values before the check. It can be a list or a single mapping. When there is more than one entry, only values that match every entry remain. `where` may contain `path`, `exists`, `kind`, `equals`, and `matches`. `path` is relative to the selected value. As in `select`, a key that contains a dot is wrapped in double quotes. `*` and `**` cannot be written in `path`. `exists`, `forbid`, and the ordinary conditions all look only at the values that `where` keeps.

```yaml
rules:
  - id: loop-until-with-test
    severity: warning
    message: "step {{ .key }} has both loop.until and test"
    check:
      select: steps.*
      where:
        - path: loop.until
          exists: true
        - path: test
          exists: true
      forbid: true
```

One `where` entry can also be written as follows.

```yaml
where:
  path: test
  exists: true
```

When `path` starts with `$.`, as in `$.if`, it is resolved from the runbook root instead of relative to the selected value. `$` alone is the root itself. Such a condition does not depend on the selected value, so it acts as a gate that is evaluated once per runbook. When any gate fails, the rule reports no problem for that runbook. When every gate holds, the relative conditions narrow the values and the check proceeds. Combined with `exists: true`, this expresses a required field that depends on the kind of runbook, such as "no top-level `if` but no `labels` either".

```yaml
rules:
  - id: included-vars-have-no-id-default
    severity: warning
    check:
      select: 'vars.*'
      where:
        - path: $.if
          matches: included
      not_matches: '^[0-9A-Za-z]{26}$|^[0-9a-fA-F-]{36}$'
  - id: standalone-needs-labels
    severity: warning
    check:
      select: labels
      where:
        - path: $.if
          exists: false
      exists: true
```

### message

When it is empty, a sentence that depends on the condition is printed. When it is written, it is a [Go text/template](https://pkg.go.dev/text/template). The four available values are below. An unknown name becomes an empty string.

| Name | Contents |
| --- | --- |
| `{{ .path }}` | `vars.password` or `steps[0]` |
| `{{ .key }}` | The last key, or a list index |
| `{{ .value }}` | The scalar as a string. A mapping or sequence is empty |
| `{{ .rule }}` | The rule `id` |

When `exists: true` and the path is absent, `path` is the deepest parent that exists. It stops before `*` and `**`, so when `steps.*.**.timeout` is absent it is `steps`. When the top level is absent, it is empty. `value` is `null` in this case.
