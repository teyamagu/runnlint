# Changelog

[日本語](CHANGELOG.md)

Versions follow [Semantic Versioning 2.0.0](https://semver.org/). How to bump them is in [docs/en/versioning.md](docs/en/versioning.md). The GitHub Release body is taken from `CHANGELOG.md`. This file is the English copy, and its `## [X.Y.Z]` headings match that file.

## [Unreleased]

## [0.5.0]

### Added

- `unquoted-string` (off by default). Reports a string without quotes in `vars`, `include.vars`, an HTTP body, or a gRPC `message`, so that a string can be told from a variable reference such as `'{{ vars.x }}'`. Numbers, booleans, null, and values with `${...}` are not reported.

### Changed

- `unexpanded-ref` also reports a faker call such as `faker.UUID()` written outside `{{ }}`. runn does not call it and sends the literal string `faker.UUID()`.

## [0.4.2]

### Changed

- Large runbooks and many files no longer walk the same runners, binds, paths, and file contents again. The result is the same when files do not change during the run.

## [0.4.1]

### Changed

- The runn release that runnlint follows is now v1.11.2. `cdpfn.go` changes only the chromedp call types. CDP action names, aliases, and arguments are the same as in v1.11.1. The schema and the parser overrides are unchanged.

### Fixed

- A steps element that is not a mapping, a named step whose value is not a mapping, and steps that are neither a sequence nor a mapping are reported in the selected language. The baseline records the English sentence. A missing yamllint command is reported the same way. Rewrite a baseline that recorded these sentences in Japanese with `--write-baseline`.

## [0.4.0]

### Added

- `unexpanded-ref` (warning). Reports a reference such as `vars.` or `steps.` written outside `{{ }}` in a value that runn expands only inside `{{ }}`, such as a request body, headers, an HTTP path, `exec`'s `command`, or `include.vars`. runn does not expand it and sends a literal string such as `vars.username`. A name bound by an earlier step is also reported when it is the whole value or is followed by a member, as in `user.id`.

### Changed

- A rules file is YAML only.

### Fixed

- `loop` `jitter` and `multiplier` are numbers. A string that is not a number is reported.
- A quoted negative SSH `port` is reported as not a positive number. Baseline matching uses the English sentence, so rewrite a record of the old sentence with `--write-baseline`.

## [0.3.0]

### Added

- `--strict`. Exits 1 on warnings as well. Info does not count, and problems hidden by `--baseline` are not counted.
- `unused-runner` (warning). Reports a runner defined in `runners` or in a step's `runner:` that no step calls. A runner called by a step inside an inline include counts as used.
- `require-test-step`. Reports a runbook that can run on its own but has no step with only `test`. A `test` on a request checks one response; a step with only `test` names what the scenario verifies. Runbooks with `if: included` are not reported. The default severity is `off`. Setting `severity` to `info` or another level in `.runnlint-runn.yaml` enables the check.
- `expr-sharp-comment` (info). Reports an expression such as `test` or `if` that has a `#` comment outside brackets. runn strips it but prints a deprecation warning asking for `//`.
- `unused-bind` (warning). Reports a name given by `bind` that neither this file's expressions nor any file that includes or needs this runbook reads. A runbook with `if: included` and no fixed-path referrer is not judged.
- `**` in a declarative rule's `select`, matching any depth. `steps.*.**.query` selects `query` under any runner, and `vars.**` selects every scalar under `vars`.
- A `where` `path` that starts with `$.`, as in `$.if`, is resolved from the runbook root. When it does not hold, the rule reports nothing for that runbook.
- `files` on a rule. An array of globs; the rule applies only to matching files. It works for built-in and declarative rules, and also for a file passed directly as an argument.
- `kind` in `check` and `where`. It requires the value to be one of `mapping`, `sequence`, `string`, `number`, `bool`, or `null`.
- In `select` and `where.path`, a segment in double quotes such as `req."/v1/{id}.json".get` is one key that may contain `.`.

### Changed

- `require-test-step` is not checked by default. Setting `severity` to `info`, `warning`, or `error` in `.runnlint-runn.yaml` enables the check.
- A declarative rule's `exists` and `forbid` look only at the values that `where` keeps. `exists` used to ignore `where`.
- Japanese documents live in `docs/ja/`.
- `{{ }}` inside mapping keys (an HTTP path, a body field name) is read as an expression, because runn expands keys too. `expr-syntax`, `var-ref`, `step-ref`, and `unused-bind` see references in keys.
- The `examples` runbooks gained a step with only `test` that names what each one verifies.

### Fixed

- `*` and `?` after `**/` in `ignore` matched across directory separators (`a/**/?.yml` matched `a/x/cc.yml`). `**/` now stands for zero or more whole directories.
- A declarative rule's `equals: null`, `not_equals: null`, and a where `equals: null` were ignored. A YAML null is never decoded, so the config loader now records that the key was written.

## [0.2.0]

### Added

- A display language. Config `language` is `ja` or `en`, and omitting it means Japanese. `--lang` overrides the config. text, github, the JSON `message`, and usage print only the selected language.
- English copies of the README, the rules file, versioning, test design, following runn, and the changelog.

### Changed

- Baseline matching for built-in problems uses the English sentence regardless of the display language. A declarative rule's `message` is stored as written. The baseline file format is now version 2. Version 1 cannot be loaded, so rewrite it with `--write-baseline`.
- Code comments are in English.

## [0.1.4]

### Added

- Show build, coverage, code-to-test ratio, and test-duration badges in the README.
- When runn's schema or CDP action definitions change, update the import, check the rules and examples, and open a fix PR.

### Changed

- Config discovery looks only for `.runnlint-runn.yaml` and `.runnlint-runn.yml`. It does not read `.runnlint.yaml`, `.runnlint.yml`, `runnlint.yaml`, or `runnlint.yml`.
- Describe built-in rules by the failure the problem reports.
- Build the test-duration badge from the duration of the CI `テスト` step.
- Document config `version`, `{{ .rule }}`, `trace` on `db-request`, `${...}` and line comments in expressions, and the shape of `bind` values. Document the command that reproduces the `included-unreferenced` example.

## [0.1.3]

### Added

- `key_matches` and `key_not_matches` on declarative rules. They check the key name of a selected value with a regular expression. A project that needs a step-name convention writes it this way. It is not a default rule.

### Changed

- `{{` inside a `test` or `bind` expression is not read as a template. `{{` inside a string does not report `expr-syntax` or `expr-braces`. Wrapping the whole expression in `{{ }}` still reports `expr-braces`.

## [0.1.2]

### Added

- `--write-baseline FILE` and `--baseline FILE`. Record existing problems and print only those that are new. Matching is by count of file, rule ID, and message, and is not affected by shifted lines.
- Inline suppression `# runnlint disable-line [rule:<id>...] [-- reason]`. A trailing comment suppresses that line. A comment line suppresses the next line. An unused suppression is reported as `unused-suppression` (warning).
- `included-unreferenced` (warning). It reports an `if: included` runbook that is not included from anywhere in the walked scope. `--include-root DIR` adds a directory to search for referrers.
- The dedicated config names `.runnlint-runn.yaml` and `.runnlint-runn.yml`. They are searched before the older names.
- `http-request`'s `options.require-leading-slash`.

### Changed

- Expressions expand `${...}` and strip `#` line comments before parsing, the same way runn does. An unset environment variable or a comment does not report `expr-syntax`.
- Nested parentheses and braces inside `{{ }}` are not mistaken for the end of the expression.
- A `bind` value may be a mapping, an array, or a number. Strings inside it are checked as expressions.
- Accept an empty `headers` (`{}` and null).
- An HTTP path that does not start with `/` is not a warning by default.
- `var-ref` treats a variable passed in `include.vars` from an including runbook as defined. An `if: included` runbook whose including runbook is not found does not check `vars`.
- When a discovered `.runnlint.yaml` or similar file is not shaped as a runnlint rules file, warn and skip it. Do not stop with exit code 2.

## [0.1.1]

- Place one detection example per default rule in `examples/bad`, and passing runbooks in `examples/valid`. Comments in the detection examples describe the broken part in Japanese.

## [0.1.0]

The first release. It checks runn-specific notation in runn runbooks.
