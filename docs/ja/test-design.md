# テスト設計

[English](../en/test-design.md)

検査の契約は [ルールファイル](configuration.md) と [runn への追従](runn-follow.md)、実行の流れ（コマンド、ファイル収集、ルール、yamllint、出力、終了コード）に分かれる。テストもその境界で分ける。

これ以降の変更は、先に失敗するテストを追加してから実装する。ここに書いた既存の契約は、いまの実装を仕様として固定するテストで確認する。

## バイナリの土台

コマンドはフラグを解釈して `app.Run` に渡す。終了コードは、`error` が1件でもあれば `1`、設定や実行の失敗は `2`、それ以外は `0` である。`warning` と `info` だけでは失敗しない。`--strict` のときは `warning` でも `1` になる。

| ID | 契約 | テスト |
| --- | --- | --- |
| BIN-01 | `-h` は 0。未知のフラグは 2 | `cmd/runnlint/main_test.go` |
| BIN-02 | `--print-config` と `--print-yamllint-config` は組み込み定義を出して 0 | 同 |
| BIN-03 | `--list-rules` は `id`、深刻度、`builtin:` または `check` | 同 |
| BIN-04 | 検査の終了コードをコマンドがそのまま返す。設定不正は 2 | 同 |
| BIN-05 | ディレクトリ走査は runbook 以外を飛ばす。`steps:` または `runners:` がある壊れた YAML は残す | `internal/app/contract_test.go` |
| BIN-06 | `ignore` はディレクトリ走査で集めたファイルだけを外す。パターンがファイルパスでも、引数のファイルは検査する。リテラルは走査パスの一致とその下。末尾の `/` を除くのはその下だけで、`examples/fixtures/openapi.yml/` は `examples/fixtures/openapi.yml` に当たらない。ベース名に当たるのはパターン全体がベース名と一致するときで、`*.gen.yml` は当たり `dir/*.yml` は `dir` の直下だけ。`**` は走査パスだけで、`**/` の後ろの `*` と `?` は 1 つの段の中に収まる。`./` 付きや、`/` を含むパターンは、走査パスの文字列が違うと当たらない。`openapi.yml` と `*.gen.yml` は絶対パスにもベース名で当たる | `internal/app/contract_test.go`、`internal/config/config_test.go` |
| BIN-07 | warning だけ、info だけでは 0。error は 1。不明な出力形式と存在しないパスは 2 | 同 |
| BIN-08 | text / github / json の形と、ファイル・行・列・ルール名での整列 | `internal/report/report_test.go` |
| BIN-09 | 継承、`extends: none`、同一 id の上書き、検証、探索順。`files` と `kind` は警告なく読み、継承したルールに `files` だけを足せる。未知の `kind`、空の `files`、空のパターン、閉じていない引用符の段は読み込みで失敗する。JSON のルールファイルは読まない | `internal/config/contract_test.go` |
| BIN-10 | yamllint の parsable 出力と、設定パスの解決 | `internal/yamllint/yamllint_test.go` |
| BIN-11 | YAML の重複キー、alias、merge、複数 document、runner 種別。DB の DSN スキームは `postgres`、`postgresql`、`pg`、`mysql`、`my`、`sqlite`、`sqlite3`、`sq`、`spanner`、`sp`、`file` である。`http`、`https`、`grpc`、`ssh`、`cdp`、`chrome` と空文字は DB ではない | `internal/runbook/parse_test.go`、`internal/runbook/kind_test.go` |
| BIN-12 | スキーマと `cdpfn.go` からキーと CDP アクションを読む。最新リリースとの差で失敗する | `internal/runnspec` |
| BIN-13 | Go の最新安定版と、依存ライセンス | `internal/gotoolchain`、`internal/license` |
| BIN-14 | 製品バージョンは semver。`--version` は `runnlint X.Y.Z`。`CHANGELOG.md` と `CHANGELOG.en.md` の `## [X.Y.Z]` が見出しとして一致し、現行版の節がある | `internal/version`、`cmd/runnlint/main_test.go` |
| BIN-15 | `--write-baseline` はすべての問題を書いて 0。`--baseline` はファイル・ルール・メッセージの件数で照合し、行がずれても既存の問題を報告しない。新しい問題だけで終了コードを決める。組み込みルールの問題のメッセージは英語で記録し、表示が日本語でもその英語で照合する。宣言的ルールの文は書いたまま。形式は version 2 で、version 1 は 2 で失敗する。読めない baseline は 2 | `internal/baseline`、`internal/app/contract_test.go`、`cmd/runnlint/main_test.go` |
| BIN-16 | 探索は `.runnlint-runn.yaml`、次に `.runnlint-runn.yml` だけを選ぶ。見つけたファイルは形が違えば 2。下の階層の未知のキーは警告して読む。`--config` は未知のキーを警告して読む | `internal/config/contract_test.go`、`internal/app/contract_test.go` |
| BIN-17 | `--strict` は warning だけでも 1 にする。info だけは 0 のまま。`--baseline` で消した warning は数えない | `cmd/runnlint/main_test.go`、`internal/app/contract_test.go` |
| BIN-18 | `--lang en` は英語で表示する。`ja` と `en` 以外は終了コード `2` である | `cmd/runnlint/main_test.go` |

BIN-12 と BIN-13 は、プロダクトの実行経路ではなく、このリポジトリの更新方針を固定する。記法定義の差を取り込んで PR にする処理は `.github/workflows/runn-follow.yml` と `cmd/runnfollow` である。差の有無は `internal/runnspec.Changed` が決める。

## 組み込みルールと独自ルール

デフォルト設定は、登録された組み込みルールを有効にする。`require-test-step` だけは `severity: off` で、設定が `info`・`warning`・`error` のいずれかを付けたときだけ問題を報告する。宣言的ルールは `uses` を持たない。`severity: off` のルールは問題を報告しない。`var-ref` の `options.ignore` と `http-request` の `options.require-leading-slash` が組み込みルールの追加設定である。

| ID | 契約 | テスト |
| --- | --- | --- |
| RULE-01 | デフォルトの `uses` は登録済みの組み込みと一致し、宣言的ルールは `check` | `internal/rules/catalog_test.go` |
| RULE-02 | 正常な HTTP、DB、map steps、動的 runner、inline include、アンカー | `lint_test.go` `TestValidRunbooks` `TestAnchorMerge` |
| RULE-03 | 代表的な組み込みの検出と深刻度 | `lint_test.go` `TestRunnSpecificRules` |
| RULE-04 | 未カバーだった組み込み。`unknown-key` と `x-`、`book-shape`、`require-steps`、`defer-experimental`、`ssh-request`、`cdp-request`、`agent-request`、`include-request`、`needs-path`、`local-path`、自分自身の step 参照 | `internal/rules/builtin_test.go` |
| RULE-05 | `var-ref` の `options.ignore` と `severity: off`。`parent.vars` は include の外では警告 | 同 |
| RULE-06 | デフォルトの `require-desc` と `no-debug` | 同 |
| RULE-07 | 宣言的ルールの `exists`、`equals`、`not_equals`、`matches`、`not_matches`、`key_matches`、`key_not_matches`、`one_of`、`min_len`、`max_len`、`where`、`forbid`、メッセージ、`steps.*`、壊れた正規表現 | `internal/rules/declare_test.go` `lint_test.go` `TestCustomRule` |
| RULE-08 | `{{ }}` は引用符の中を式の終わりにしない。時間の数値とテンプレート | `internal/rules/expr_test.go` |
| RULE-09 | 各検査関数の分岐。HTTP の media type、gRPC の `message` / `messages`、DB、exec、SSH、CDP の引数、agent、include、runner 設定、book の型、step 参照の可視性、`parent.vars`、`i` と `previous` | `internal/rules/branch_test.go` |
| RULE-10 | yamllint が無いとき、`missing` の深刻度で問題を報告する。`off` と無効化では問題を報告しない | `internal/yamllint/yamllint_test.go` |
| RULE-11 | `examples/bad/<ルール id>.yml` は、その既定ルールの問題を報告する。デフォルトが `off` のルールは `info` にしてから出す。`examples/valid` は問題を報告しない | `internal/rules/examples_test.go` |
| RULE-12 | 式は、runn と同じく値の `${...}` を展開してから解析する。未設定の環境変数でも `expr-syntax`、`var-ref`、`step-ref` を出さない | `internal/rules/falsepositive_test.go` |
| RULE-13 | `test` や `if` などの式は、括弧の外の `#` から行末をコメントとして取り除いてから解析する。文字列リテラルとクロージャの `#` は残す。`{{ }}` の中は取り除かない | 同 |
| RULE-14 | `{{ }}` は式の `( )` `[ ]` `{ }` の中の `}}` を終わりにしない。括弧が釣り合わないときは引用符の外で最初の `}}` で切る | 同 |
| RULE-15 | `bind` の値は mapping、配列、数値も受ける。中の文字列は式として検査する | 同 |
| RULE-16 | `included-unreferenced` は、走査範囲か `--include-root` の中にある `if: included`（`included == true`、`included && ...` を含む）の runbook が、どこからも include されていないときだけ出す。`||`、`!`、`if` 無し、動的な参照で照合しうるもの、直接渡しただけのファイルは出さない。ignore したファイルも参照元に数える | `internal/rules/includes_test.go`（`testdata/included`）、`internal/app/contract_test.go` |
| RULE-17 | `# runnlint disable-line` は行末ならその行、コメント行なら次の空でもコメントでもない行の問題を、全ルール共通の層で報告しない。複数行スカラーの問題はキーの行で報告しないようにできる。引用符とブロックの中の `#` は、問題を報告しない印ではない。`unused-suppression` は、「この行の問題は報告しない」という印がどの問題の報告も止めなかったときに出す。存在しないルール名、yamllint の問題を runnlint の印で止めようとした、`disable-line` 以外、その行には問題が無い、`|` や `>` の中に書いた。`severity: off` のルールを名指しした印は出さない。baseline より先に効く | `internal/rules/suppress_test.go`、`internal/app/contract_test.go` |
| RULE-18 | HTTP と gRPC の空の `headers`（`{}` と null）は受ける | `internal/rules/falsepositive_test.go` |
| RULE-19 | `/` で始まらない HTTP の path は既定で問題を報告しない。`options.require-leading-slash: true` のときだけ warning | 同 |
| RULE-20 | `var-ref` は、include 元の `include.vars` で渡す変数を定義済みとする。include 元があれば `parent.vars` を外と言わない。include 元が見つからない `if: included` の runbook では `vars` を調べない | `internal/rules/includes_test.go`（`testdata/includevars`） |
| RULE-21 | `test` と `bind` の式の中の `{{` はテンプレートにしない。値全体が1つの `{{ }}` のときは中身を式として解析し、`expr-braces` を出す。`{{` で始まるが1つに収まらないときは `expr-braces` だけで、式の解析エラーは出さない | `internal/rules/falsepositive_test.go` |
| RULE-22 | `unused-runner` は、`runners` と step の `runner:` の runner のうち、その runbook と inline include のどの step も呼ばないものを warning で出す。予約語の名前は出さない。`require-test-step` はデフォルトでは出さない。設定で `severity` を `info` などにすると、トップレベルの `if` が `included` を要しない runbook に、runner の呼び出し・include・exec・`runner:` が無く `test` だけの step（`desc`・`if`・`dump`・`bind` は添えてよい）が本体にも inline include にも無いとき、`steps` の行にその深刻度で出す。`if: included` の runbook と step が無い runbook は出さない | `internal/rules/unused_test.go` |
| RULE-23 | `expr-sharp-comment` は、`test`・`if`・`until`・`bind` などの式に括弧の外の `#` コメントがあるとき、その欄の行に info で出す。文字列の中の `#`、クロージャの `#`、`//` のコメントは出さない。YAML のコメント（空白の後の `#`）は値に含まれないので出さない | `internal/rules/sharp_comment_test.go` |
| RULE-24 | `unused-bind` は、`bind` の名前がこのファイルの式にも、固定パスか動的パスで include するファイルや `needs` するファイルの式にも出てこないとき、キーの行に warning で出す。`if: included` で固定パスの参照元が無い runbook と、式として読めない値を持つファイルは出さない。inline include の中の bind を同じファイルが読めば出さない。`a.b` のキーは `a` の参照。mapping のキー（HTTP のパス、body の項目名）の中の `{{ }}` も式として読み、bind の参照・`var-ref`・`expr-syntax` の対象にする | `internal/rules/unused_bind_test.go`（`testdata/unusedbind`） |
| RULE-25 | `equals: null`、`not_equals: null`、`where` の `equals: null` は書いたとおりに効く。YAML の null は decode されないので、キーが書かれたことを設定の読み込みで別に記録する | `internal/rules/declare_test.go` `TestEqualsNullIsNotIgnored` |
| RULE-26 | `select` の `**` は 0 段以上で、mapping の値と sequence の要素を深さを問わず辿る。末尾の `**` はスカラーだけを選ぶ。`*` は1段のまま。`exists: true` の位置は `*` と `**` の手前の親。二重引用符で囲んだ段は `.` を含む1つのキーで、`*` と `$` の意味を消す。`.` を含むキーは `path` でも引用符付き | `internal/rules/declare_test.go`、`internal/runbook/path_test.go` |
| RULE-27 | `where` の `$.` はルートから辿る門で、合わなければそのルールは何も出さない。`exists` と `forbid` も `where` で残った値だけを見る。`kind` は `check` でも `where` でも6種の型名を受け、違えば実際の型と期待した型を文に出す | `internal/rules/declare_test.go` |
| RULE-28 | `files` は `ignore` と同じ当て方で、`uses` にも `check` にも効き、直接渡したファイルにも当たる。受け入れ条件の6ルール（UUID 直書き、`if: included` の ID 既定値、`labels` 必須、`integrations/**` は include だけ、list 形式の `steps` 禁止、`__typename` 禁止）が正例と負例で固定されている | `internal/rules/declare_test.go`、`internal/config/contract_test.go`、`internal/app/contract_test.go` |
| RULE-29 | 無いキーの診断は親の行に付く。あるが型が違う値の診断は、その値の行に付く。`query`、`command`、`prompt`、`actions`、HTTP の body、`steps` を見る。数値の DB リクエストも、その値の行に付く | `internal/rules/shape_test.go` |
| RULE-30 | runn の parse は最初の問題で戻る。linter は同じキーを同じ順で読んだあと、残りのキーも見る。1つの step から、gRPC の `timeout` と `message`、DB の `query` と `trace`、exec の `command` と `shell` と `background`、include の `path` と `steps`、HTTP runner の `timeout` と `skipVerify`、step の `desc` と `if` と `test` の診断が残る | `internal/rules/layout_test.go` |
| RULE-31 | 1つの検査関数が積む診断の順は、runn が読むキー順である。YAML ではキーを逆順に書き、`Lint` の行と列の整列を通さない。HTTP runner は `endpoint`、`skipValidateRequest`、`skipValidateResponse`、`skipCircularReferenceCheck`、`notFollowRedirect`、`skipVerify`、`timeout`、`useCookie`、`trace`。gRPC runner は `tls`、`skipVerify`、文字列リスト、`trace`。SSH は `port`、identity、`keepSession`、`keyboardInteractive`。CDP は `flags`、`timeout`。agent は `agent`、`tools`、`permissions`、`interactive`。HTTP と gRPC と DB と exec と include のリクエスト、step の `if` から `bind` まで、book の `desc` から `trace` までもこの順である | `internal/rules/order_test.go` |
| RULE-32 | `unexpanded-ref` は、`{{ }}` の中だけを展開する値とキー（`include.vars`、body、パス、ヘッダー、`exec` の `command`、`dump.out`、ルートの `vars`、inline include の step）で、`{{ }}` の外にある `vars`・`steps`・`current`・`previous`・`parent`・`needs` への参照を、その値の行に warning で出し、文に参照を出す。式の欄、`desc`、`labels`、`{{ }}` の中、ファイル名（`vars.yml`）、ドットの後の名前、`$vars.x`、メールアドレス、閉じていない `{{` は出さない。前に動く step が bind した名前は、step の値の全体か、メンバーが続くときに出す。step 自身の bind、後に動く step の bind、ルートの `vars`、文の途中の名前だけ、は出さない | `internal/rules/unexpanded_test.go` |
| RULE-33 | `unquoted-string` は既定で off で、有効にすると、ルートの `vars`、`include.vars`、HTTP の body、gRPC の `message` と `messages` にある引用符の無い文字列を、その値の行に出す。日付も出す。ヘッダー、パス、`exec` の `command`、`desc`、`labels`、式、引用した値、ブロック、型を明示した値、数値、真偽値、null、`${...}` を含む値、GraphQL の `query` と `operationName`、`messages` の `receive` と `close` は出さない。アンカーで共有した値と inline include の中の値は1回だけ出す | `internal/rules/unquoted_test.go` |
| RULE-34 | `unexpanded-ref` は、`{{ }}` の外の faker の呼び出し（`faker.UUID()`）を、引用符の有無によらず値とキーの行に出す。式の中の呼び出し、`(` の無い名前、小文字で始まる名前、`myfaker.UUID()` は出さない | `internal/rules/unexpanded_test.go` `TestUnexpandedFakerCall` |

RULE-03 は各ルールの主経路を1件ずつ見る。RULE-04 と RULE-07 は、そこから漏れていた契約をルール単位で見る。RULE-09 は、その中の分岐をメッセージまで固定する。RULE-29 は診断の行を固定する。RULE-30 は、1つの step で後のキーの診断も残ることを固定する。RULE-31 は、検査関数が積む順を固定する。

## ルールのバリエーション網羅

各ルールの振る舞いは、因子（入力の変わり方）と水準（その値）を表にした行列テストで固定する。`internal/rules/matrix_*_test.go` がそれで、`pairwise_test.go` の生成器が、どの 2 因子の組み合わせも少なくとも 1 行に現れる行（2 因子間網羅）を作り、さらに各因子を 1 つずつ基準から動かした行（base choice）を足す。期待値は実装ではなく文書の契約から書いたオラクルで決め、行の名前は選んだ水準なので、落ちた行だけを `-run` で再実行できる。報告が出る行と出ない行の両方が一定数あることも確かめる（オラクルが退化していない保証）。

| ID | ルール | 因子 | テスト |
| --- | --- | --- | --- |
| MAT-01 | `unused-bind` | トップレベルの `if`、bind のキーの形、同じファイルの参照箇所、呼び出し元の種類、参照元を読むか、steps の形式 | `matrix_unused_bind_test.go` |
| MAT-02 | `unused-runner` | 定義の場所、名前（予約語）、呼び出しの場所、steps の形式、runner の種別 | `matrix_unused_runner_test.go` |
| MAT-03 | `require-test-step` | トップレベルの `if` の形、検証 step の形、steps の有無、steps の形式 | `matrix_require_test_step_test.go` |
| MAT-04 | `expr-sharp-comment` | 欄、コメントの位置、スカラーの書き方、step 数 | `matrix_sharp_comment_test.go` |
| MAT-05 | キーの中の `{{ }}` | キーの深さ、中身、steps の形式 | `matrix_key_template_test.go` |
| MAT-06 | `var-ref` | 参照箇所、定義の出どころ、`if: included`、参照元を読むか、呼び出し元の種類 | `matrix_var_ref_test.go` |
| MAT-07 | `included-unreferenced` | `if` の形、参照元の種類、判定範囲 | `matrix_included_unreferenced_test.go` |
| MAT-08 | `step-ref` | steps の形式、参照の形、参照先の位置、参照箇所、`defer` | `matrix_step_ref_test.go` |
| MAT-09 | `loop-index`、`previous-step` | 参照箇所、loop の有無と場所、step の位置、識別子の形 | `matrix_loop_previous_test.go` |
| MAT-10 | `step-shape` | main runner の数、companion、`runner:`、注釈、steps の形式 | `matrix_step_shape_test.go` |
| MAT-11 | `http-request` | path、method、body、headers、useCookie と trace | `matrix_http_request_test.go` |
| MAT-12 | `runner-reserved`、`runner-config`、`runner-defined` | 定義の場所、名前、値の形、呼び出し | `matrix_runner_test.go` |
| MAT-13 | `grpc-request`、`db-request`、`exec-request`、`ssh-request`、`cdp-request`、`agent-request`、`include-request` | 形のバリエーション、未知のキー、steps の形式 | `matrix_request_shapes_test.go` |
| MAT-14 | `book-shape`、`unknown-key`、`require-steps`、`label-format`、`duplicate-key`、`defer-experimental`、`require-desc`、`no-debug`、`loop-until-with-test` | トップレベルの欄と値の形、steps の値、ラベルの位置と値、重複の場所、`defer` の値 | `matrix_book_test.go` |
| MAT-15 | `include-path`、`needs-path`、`local-path` | 欄、パスの書き方、ファイルの有無 | `matrix_path_test.go` |
| MAT-16 | `expr-syntax`、`expr-braces` | 欄、式の中身、スカラーの書き方 | `matrix_expr_test.go` |
| MAT-17 | `# runnlint disable-line`、`unused-suppression` | 位置、ルールの指定、対象の問題、理由の有無 | `matrix_suppress_test.go` |
| MAT-18 | 宣言的ルールの判定 | 演算子、値の種類、`select` の形 | `matrix_declarative_test.go` |
| MAT-19 | `unexpanded-ref` | 欄、参照の書き方、参照の名前（bind の名前を含む） | `matrix_unexpanded_ref_test.go` |
| MAT-20 | `unquoted-string` | 欄、値の書き方、値の入れ子、steps の形式 | `matrix_unquoted_string_test.go` |

分岐の網羅は `cov_<ソースファイル名>_test.go` が受け持つ。`parse.go`、`dump.go`、`bind.go` の残りの分岐は `cov_step_test.go` が、`loop.go` の book 側の残りの分岐は `cov_book_test.go` が実行する。到達できない行は各ファイルの先頭コメントに理由を書く。
