# ルールファイル

[English](../en/configuration.md)

runnlint が runbook を検査するときの設定である。YAML で書く。

## 探索

`-c` / `--config` が無いとき、カレントディレクトリから親へ、各ディレクトリで次の順に探して最初の1件を使う。

1. `.runnlint-runn.yaml`
2. `.runnlint-runn.yml`

見つけたファイルは読み飛ばさない。形が違えば終了コード `2` で失敗する。形の違いには、トップレベルに未知のキーがある、型が違う、`version` が `1` でない、YAML として読めない、を含む。`rules` の項目の中など、トップレベルより下の未知のキーは書き損じとみなし、`warning:` を出したうえで読み込む。

`--config` で渡したファイルは、未知のキーや `1` 以外の `version` があっても `warning:` を出して読み込む。

見つからなければ、バイナリに埋め込んだデフォルトを使う。中身は次で確認できる。

```console
runnlint --print-config
runnlint --list-rules
```

`--list-rules` は、読み込んだ結果の `id`、`severity`、種別（`builtin:名前` または `check`）を出す。

## 全体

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

| フィールド | 意味 |
| --- | --- |
| `version` | ルールファイルの版。いま受け付けるのは `1` だけである。省略すると、継承後に `1` が残る。`1` でないときの扱いは「探索」のとおりである。 |
| `language` | 問題、読み込みエラー、`-h` の表示言語。`ja` または `en`。省略すると日本語である。`--lang` を付けると、こちらが優先する。それ以外の値は終了コード `2` である。表示は選んだ言語の文だけである。baseline に書く組み込みルールの問題は、この設定にかかわらず英語である。 |
| `extends` | `default` または省略でデフォルトを継承する。`none`（大文字小文字を問わない）で継承しない。 |
| `ignore` | ディレクトリ走査で読み飛ばすパス。コマンドの引数にファイルを渡したときは適用しない。指定するとデフォルトの一覧の後ろに足す。キーを省略するとデフォルトのままである。 |
| `yamllint` | 一般的な YAML 検査の委譲先。書いた項目だけを上書きする。 |
| `rules` | ルールの一覧。同じ `id` はマージされ、未知の `id` は末尾に足される。 |

## 継承

デフォルトのルールを残したまま、一部だけ変えるのが通常の書き方である。

同じ `id` の項目は、次の規則で重なる。

- `severity` を書くと、その値に変わる。
- `message` を書くと、その文字列に変わる。組み込みルールはメッセージを自分で出すので、`message` は宣言的ルールにだけ効く。
- `options` はキーごとに上書きする。リストの中身は結合しない。
- `check` を書き `uses` を書かないと、組み込み実装を外して宣言的ルールに差し替える。
- `uses` を書くと、その組み込み実装に差し替える。同時に `check` を書かない場合、既存の `check` は消える。

1つのファイルに同じ `id` を複数書くとエラーにはならず、後ろの項目が前の項目へ同じ規則で上書きされる。`extends: none` のときはマージせず、同じ `id` が2つあると読み込みに失敗する。

`severity` を省いた項目は、マージの前に `error` になる。デフォルトが `warning` のルールへ `options` だけ足したいときは、`severity` も明示する。省くと `error` に上がる。

```yaml
rules:
  - id: var-ref
    severity: warning
    options:
      ignore:
        - token
```

ルールを止めるときは、その `id` に `severity: off` を書く。`off` のルールは `uses` も `check` も要らない。

```yaml
rules:
  - id: var-ref
    severity: off
```

## ignore

ディレクトリを走査して集めたファイルのうち、検査しないパスである。パターンには、ディレクトリもファイルのパスも書ける。

パターンを見るのは、引数がディレクトリのときだけである。引数にファイルを書いたときは、パターンに一致していても検査する。

| 書き方 | 例 |
| --- | --- |
| ファイルのパス | `examples/fixtures/openapi.yml` は、走査で得たパスがこれと一致するファイル。`examples/valid/openapi.yml` はこのパターンに当たらない |
| ディレクトリ | `examples/bad` や `vendor` は、そのパスとその下。`vendor` は `/` を含まないので、ベース名が `vendor` のファイルにも当たる |
| ベース名 | `openapi.yml` は、ディレクトリが違ってもベース名が `openapi.yml` のファイル |
| `*` と `?` | `*.gen.yml` はベース名にも当たる。`dir/*.yml` は `dir` の直下だけ。`*` と `?` はディレクトリ区切りをまたがない |
| `**` | `vendor/**` は、走査で得たパスが `vendor/` 以下のファイル。途中のディレクトリをまたぐ。`other/vendor/a.yml` には当たらない。`**/` は 0 個以上のディレクトリ全体なので、その後ろの `*` と `?` は 1 つの段の中に収まる。`a/**/?.yml` は `a/c.yml` と `a/x/c.yml` に当たり、`a/x/cc.yml` には当たらない |

`.git`、`vendor`、`node_modules` は、`ignore` が無くてもディレクトリごと降りない。include の参照元としても読まない。

`ignore` で検査から外したファイルは、include の参照元としては読む。範囲は「included-unreferenced の検査範囲」である。

## yamllint

一般的な YAML の検査を、外部コマンドの yamllint に渡す設定である。

| フィールド | 意味 |
| --- | --- |
| `enabled` | `true` / `false`。省略時は有効である。 |
| `bin` | 実行ファイル名。省略時は `yamllint`。 |
| `config` | yamllint 自身の設定ファイル。相対パスは、ルールファイルがあるディレクトリから探す。 |
| `missing` | コマンドが無いときの深刻度。`error`、`warning`、`info`、`off`。省略時は `warning`。 |

`config` を書かないときは、runbook 向けに緩めた組み込み設定を渡す。内容は `runnlint --print-yamllint-config` で見られる。`extends: none` でも、`bin` と `missing` を空のままにすると、それぞれ `yamllint` と `warning` になる。yamllint を止めるには `enabled: false` を書く。

問題のルール ID は `yamllint/trailing-spaces` のように、yamllint のルール名に接頭辞を付けたものである。実行時に外すには `--no-yamllint` を使う。

## ルールの共通項目

組み込みの深刻度を変えるときも、YAML だけでルールを足すときも、ここを書く。

```yaml
rules:
  - id: no-plain-password
    severity: error
    message: "vars.password は ${VAR} を参照してください"
    check:
      select: vars.password
      matches: '^\$\{.+\}$'
```

| フィールド | 意味 |
| --- | --- |
| `id` | 問題に付く名前。設定内で一意である。 |
| `uses` | 組み込み実装の名前。`id` と別の名前にもできる。 |
| `severity` | `error`、`warning`、`info`、`off`。省略すると `error`。 |
| `message` | 宣言的ルールのメッセージ。 |
| `files` | このルールを当てるファイルのパターンの配列。省略するとすべてのファイルに当てる。 |
| `check` | 宣言的ルールの条件。`uses` と同時には書けない。 |
| `options` | 組み込み実装へ渡す追加設定。 |

`off` 以外では、`uses` か `check` のどちらかが必要である。`check.select` は空にできない。未知の `uses` は実行前に失敗し、終了コードは `2` である。

### files

`files` を書くと、パターンに当たるファイルにだけそのルールを当てる。組み込みルール（`uses`）にも宣言的ルール（`check`）にも効く。継承したルールに `files` だけを書いて、範囲を狭めることもできる。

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

パターンの当て方は「ignore」と同じである。走査で得たパス（スラッシュ区切り）とそのベース名に当て、`**` を含むパターンは走査で得たパスだけに当てる。違いは1つで、`ignore` は引数がディレクトリのときだけ見るが、`files` は引数にファイルを渡したときにも見る。`runnlint integrations/a.yml` と書けば、`integrations/**` のルールが当たる。走査で得たパスは引数のディレクトリを起点にするので、`runnlint .` では `integrations/a.yml`、`runnlint books` では `books/integrations/a.yml` である。`files: []` と、空のパターンは、設定の読み込みで失敗する。

## 組み込みルール

`uses` に書ける名前、初期の深刻度、その問題である。`id` を同じ名前にして `severity` だけ変えるのが通常である。

| uses | デフォルト | 問題 |
| --- | --- | --- |
| `duplicate-key` | error | 同じ mapping に、同じキーが2回書いてある |
| `unknown-key` | error | トップレベルに、runbook のフィールドでも `x-` 始まりでも `<<` でもないキーがある |
| `book-shape` | error | runbook 直下のフィールドの値が、runn の形になっていない |
| `require-steps` | error | 実行する step が無い |
| `label-format` | error | label が空であるか、空白や `!+=|.*%^?><` を含んでいる。文字列でないときもこの id である |
| `runner-reserved` | error | runner の名前に、`test` や `exec` などの予約語を使っている |
| `runner-config` | error | runner の種別が分からない、またはその種別の設定が runn の形になっていない |
| `runner-defined` | error | step が、定義されていない runner を呼んでいる |
| `step-shape` | error | 1つの step で、実行する処理が1つに決まっていない。`if` や `dump` など、step に添える値の形が違うときもこの id である |
| `http-request` | error | HTTP の呼び出しが runn の形になっていない |
| `grpc-request` | error | gRPC の呼び出しが runn の形になっていない |
| `db-request` | error | DB の step に、実行する SQL が無い。`trace` の形が違うときもこの id である |
| `exec-request` | error | exec に、実行するコマンドが無い、または付随する項目の形が違う |
| `ssh-request` | error | SSH の step に `command` 以外が書いてある、または `command` が無い |
| `cdp-request` | error | ブラウザ操作の `actions` が、runn の操作として成り立っていない |
| `agent-request` | error | agent への依頼文が無い、または形が違う |
| `include-request` | error | include が、取り込む runbook を1つに決めていない |
| `include-path` | warning | include の参照先ファイルが無い |
| `needs-path` | warning | `needs` の参照先ファイルが無い |
| `local-path` | warning | runner が参照する証明書や proto などのファイルが無い |
| `expr-syntax` | error | `{{ }}` や `test` などの式が、式として読めない |
| `expr-braces` | warning | 式として読む欄を `{{ }}` で包んでいる |
| `unexpanded-ref` | warning | リクエストの body やヘッダー、HTTP のパス、`exec` の `command`、`include.vars` など、`{{ }}` の中だけを展開する値に、`vars.` や `steps.`、前の step が bind した名前などの参照が `{{ }}` の外で書いてある。runn はこの値を展開せず、文字列のまま送る。範囲は「unexpanded-ref の検査範囲」 |
| `unquoted-string` | off | `vars`、`include.vars`、HTTP の body、gRPC の `message` に、引用符の無い文字列がある。範囲は「unquoted-string の検査範囲」。デフォルトでは検査しない |
| `expr-sharp-comment` | info | `test`、`if`、`until`、`bind` などの式に、括弧の外の `#` コメントがある。runn は取り除いて動くが「`#` comment is deprecated. Use `//` instead.」と警告する。文字列の中の `#` と、`( )` や `{ }` の中のクロージャの `#` は報告しない。`{{ }}` の中は見ない |
| `step-ref` | error | 配列の step を名前で参照している、名前付きの step を番号で参照している、またはまだ実行されていない step を参照している |
| `var-ref` | warning | `vars` に無い変数を参照している |
| `loop-index` | warning | `loop` の外で添字 `i` を使っている |
| `previous-step` | warning | 直前の step が無い場所で `previous` を使っている |
| `defer-experimental` | info | `defer` は実験的機能である |
| `unused-runner` | warning | `runners` や `runner:` で定義した runner を、どの step も呼んでいない。inline include の中の step が呼ぶものは使っているとみなす。予約語の名前は `runner-reserved` に任せる |
| `unused-bind` | warning | `bind` で付けた名前を、このファイルの式も、この runbook を include・needs するファイルの式も読んでいない。範囲は「unused-bind の検査範囲」 |
| `require-test-step` | off | 単独で実行できる runbook に、`test` だけの step が無い。リクエストに付けた `test` は1つの応答の確認で、`test` だけの step はシナリオで確かめたいことを名前にする。トップレベルの `if` が `included` を要する runbook は呼び出し側が確かめるので対象外である。step が無い runbook は `require-steps` に任せる。デフォルトでは検査しない |
| `included-unreferenced` | warning | include されたときだけ動く runbook が、どこからも include されていない |
| `unused-suppression` | warning | `# runnlint disable-line` が、どの問題の報告も止めなかった |

```yaml
rules:
  - id: require-test-step
    severity: info
  - id: unquoted-string
    severity: warning
```

`options` を読む組み込みルールは `var-ref` と `http-request` である。

```yaml
rules:
  - id: var-ref
    severity: warning
    options:
      ignore:
        - token
```

`ignore` は文字列の配列である。ここに書いた名前は、`vars` にも `parent.vars` にも無くても問題を報告しない。CLI から渡す変数向けである。

include 元から渡す変数は、`ignore` に書かなくても数える。lint の前に、走査したディレクトリと `--include-root`、引数のファイルから include を集める（`included-unreferenced` と同じ範囲である）。

- include 元が見つかったときは、どれかの include 元が `include.vars` で渡す変数を定義済みとする。`include.vars` が mapping でなく中身が分からないときは、そのファイルの `vars` を調べない。`parent.vars` も、include 元ごとに違うので調べない。
- パスに `{{ }}` や `${...}` を含む include は、参照先になりうるファイルに、渡しうる変数として `include.vars` を足すだけである。include 元が見つかったとは扱わない。
- include 元が見つからず、トップレベルの `if` が `included` の runbook は、ファイルを1つだけ渡したときも `vars` を調べない。include されて動く前提である。
- それ以外の runbook は、これまでどおり、その runbook の `vars` だけを見る。

`http-request` は `options.require-leading-slash` を読む。`true` にすると、`/` でも `://` でも始まらない path（`graphql` など）を、この id の warning として報告する。runn は endpoint と path をつないで動かすので、既定ではこの path を問題として報告しない。

```yaml
rules:
  - id: http-request
    severity: error
    options:
      require-leading-slash: true
```

### 式と step の参照

`expr-syntax` が見るのは、`{{ }}` の中と、`test`、`if`、`until`、`bind` である。`{{ }}` は mapping の値だけでなく、HTTP のパスや body の項目名のようなキーの中も見る。runn はキーも展開するためである。検査の前に、値の `${...}` を展開し、括弧の外の `#` から行末をコメントとして除く。`test` と `bind` の式の中にある `{{` はテンプレートにしない。`bind` は文字列のほか、mapping、配列、数値も受け、中の文字列を式として検査する。

`expr-braces` の `test` と `bind` は、値全体が `{{ }}` のときだけ報告する。文字列の中の `{{` は見ない。

`step-ref` では、自分自身の step は参照できる。

### unexpanded-ref の検査範囲

runn が式として評価するのは、`test`、`if`、`bind`、`dump`（文字列と `dump.expr`）、`loop` の `until` と `count` である。そのほかの値は `{{ }}` の中だけを展開する。たとえば次の `username` は、変数の値ではなく `vars.username` という文字列として渡る。

```yaml
- include:
    path: child.yml
    vars:
      username: vars.username        # 文字列 "vars.username" が渡る
      # username: '{{ vars.username }}' と書く
```

このルールは、式の欄、`desc`、`labels`、include の `skipTest` と `force` を除いた値と mapping のキーで、`{{ }}` の外にある `vars`、`steps`、`current`、`previous`、`parent`、`needs` への参照を報告する。参照は、その名前の直後に `.` と英字か `_`、または `[` と数字か引用符が続くものである。次のものは参照とみなさない。

- 直前が英数字、`_`、`.`、`$`、`-` のもの。ホスト名（`api.vars.example.com`）、jq のパス（`.vars.x`）、シェルの変数（`$vars.x`）である
- `vars.yml` や `steps.json` のような、拡張子だけが続くファイル名
- `@` を含むメールアドレス
- `{{` が閉じていない文字列。`expr-syntax` が報告する

`included`、`env`、`cookies` などほかの名前は、普通の語としても書かれるので見ない。

`{{ }}` の外に書いた `faker.UUID()` のような faker の呼び出しも、呼ばれずに文字列のまま渡るので報告する。`faker.` の直後が英大文字で、名前の後に `(` が続くものだけを見る。`faker.UUID` や `faker.example.com` は報告しない。

`bind` で付けた名前は、`{{ example }}` のように接頭辞なしで読む。このルールは、前に動く step が bind した名前を `{{ }}` の外に書いたものも報告する。前の step で次のように bind したときの、後ろの step の値での扱いは表のとおりである。

```yaml
- bind:
    example: current.res.body.example
    user: current.res.body.user
```

| 書いた値 | 報告 | 理由 |
| --- | --- | --- |
| `example` | する | 値が名前だけで、前後に何も無い |
| `user.id` | する | 名前のすぐ後に `.id` が付いている |
| `user[0]` | する | 名前のすぐ後に `[0]` が付いている |
| `echo user.id` | する | 文の中でも、名前のすぐ後に `.id` が付いている |
| `Bearer example` | しない | 文の中に名前だけがあり、普通の語と区別できない |
| `{{ example }}` | しない | `{{ }}` で囲んである |

次の場所では、bind の名前を見ない。

- その名前を bind した step 自身と、それより前に動く step。まだ値が入っていない。前後は `step-ref` と同じく `defer` を含めて決める
- ルートの `vars` と `runners`。step より前に読む
- mapping のキー。`example:` は項目名とみなす

### unquoted-string の検査範囲

`active` のような引用符の無い文字列は、`'{{ vars.status }}'` と並ぶと、文字列なのか変数なのかを見分けにくい。このルールは、テストやリクエストに渡すデータの中の、引用符の無い文字列を報告する。引用符を付けても、runn が読む値は変わらない。

```yaml
vars:
  status: active                  # 報告する
  kind: 'book'                    # 報告しない
  date: 2024-01-01                # 報告する。runn は日付を文字列として読む
  limit: 100                      # 報告しない。数値、真偽値、null は文字列ではない
  token: ${API_TOKEN}             # 報告しない
```

見るのは次の場所の値で、mapping と配列の中も辿る。

- ルートの `vars` と、include の `vars`
- HTTP の body。`query` が GraphQL の文書のときは、`query` と `operationName` を除く
- gRPC の `message` と `messages`。`messages` の要素に書く `receive` と `close` は runn の操作なので除く

ヘッダー、パス、`exec` の `command`、`desc`、`labels`、`runners`、include の `path`、mapping のキーは見ない。`test` や `bind` などの式も見ない。式の中の引用符は、式の文法で決まる。

次の値は報告しない。

- 単一引用符か二重引用符で囲んだ文字列、`|` と `>` のブロック、`!!str` のような型を明示した値
- `${...}` を含む値。runn は YAML を読む前に環境変数を展開するので、引用符を付けると型が変わることがある
- エイリアス（`*name`）。アンカーを付けた値を書いた行で、1回だけ報告する

### unused-bind の検査範囲

`bind` で付けた名前は、同じ runbook の式から名前のまま読めるほか、include した側からは `steps.<n>.<名前>` や `previous.<名前>`、`needs` で読み込んだ側からは `needs.<名前>.<bind 名>` で読める。このルールは次の順で「読まれている」とみて、どれにも当たらない bind を問題として報告する。

- このファイルの式（`test`、`if`、`until`、`dump`、`bind` の値、`{{ }}`）のどこかに、その名前が識別子かメンバー名として出てくる
- このファイルを固定パスで include するファイル、`{{ }}` や `${...}` を含むパスで include しうるファイル、`needs` に書いたファイルの式のどこかに、その名前が出てくる。`include.vars` の値は runn が呼び出し側の式として評価するので、`{{ }}` が無くても式として読めれば数える。参照元を読む範囲は「included-unreferenced の検査範囲」と同じである

次のときは検査しない。トップレベルの `if` が `included` を要する runbook を、固定パスで include も needs もするファイルが無いとき（呼び出し元が走査の外にあるかもしれないため）。このファイルか参照元のどれかに、式として読めない値があるとき。`a.b` や `a[0]` のような bind のキーは、すでにある `a` への代入なので、新しい名前ではなく `a` の参照として数える。

### included-unreferenced の検査範囲

`if: included` は「include されたときだけ動く」という意味である。どこからも include されていない runbook は実行されず、置き去りになっている。このルールは、ほかのファイルからの参照を見る。見る範囲は次のとおりである。

- 検査するのは、ディレクトリを渡して走査したファイルと、`--include-root` の中のファイルだけである。ファイルを直接渡したときは、そのファイルが `--include-root` の中に無ければ検査しない。
- 参照元として、走査したディレクトリと `--include-root` の中の YAML をすべて読む。`ignore` で検査から外したファイルも参照元として読む。直接渡したファイルも参照元になる。
- include のパスは `include-path` と同じく、include する側のファイルのあるディレクトリから解決する。`include: path`、`include.path`、include runner の `path` を参照として数える。
- `{{ }}` や `${...}` を含むパスは値が分からないので、最後の動的な部分より後ろの文字列で終わるファイルをすべて参照されていると数える。`{{ vars.name }}.yml` なら、すべての `.yml` が該当する。
- `if` が `included || ...` や `!included` のように単体でも真になりうる式は対象外である。`included && ...` は、include されたときにしか動かないので対象にする。

include 元が走査範囲の外にあるときは、親ディレクトリを `--include-root` に足す。

```console
runnlint --include-root . books/payments
```

デフォルトには、宣言的ルールも入っている。`require-desc` は `desc` が無いこと、`no-debug` は `debug` が有効なこと、`loop-until-with-test` は同じ step に `loop.until` と `test` があることの問題を報告する。`test` は毎周評価されるので、リトライが始まる前に失敗する。これらに `uses` はない。

## 宣言的ルール

`check` は、runbook の値を選んで条件を見る。コードは要らない。

```yaml
rules:
  - id: no-plain-password
    severity: error
    message: "{{ .path }} は ${VAR} を参照してください"
    check:
      select: vars.password
      matches: '^\$\{.+\}$'
```

### select

ドット区切りである。`*` は mapping の各値、または sequence の各要素で、1段だけ降りる。`**` は 0 段以上の任意の段で、mapping の値と sequence の要素を深さを問わず辿る。`steps` が list でも map でも `steps.*` で各 step を指す。

| select | 指すもの |
| --- | --- |
| `desc` | トップレベルの `desc` |
| `vars.password` | `vars` の `password` |
| `steps.*` | 各 step |
| `steps.*.test` | 各 step の `test` |
| `steps.*.**.query` | どの runner 名、どの path やメソッドの下にあっても、step の中の `query` |
| `vars.**` | `vars` の下にあるスカラーすべて。深さは問わない |
| `steps.*.req."/v1/{id}.json".get` | `.` を含むキー `/v1/{id}.json` を1つの段として辿る |

`**` が途中にあるときは、その後ろの段が見つかるまで何段でも降りる。0 段も含むので、`vars.**.flat` は `vars.flat` にも当たる。`**` が最後にあるときは、そこから下のスカラーをすべて選ぶ。選んだ値自身がスカラーなら、それを選ぶ。mapping や sequence そのものは選ばない。

キーに `.` が含まれるときは、その段を二重引用符で囲む。囲んだ段は `*`、`**`、`$` を書いても文字どおりのキーとして扱う。`vars."*"` はキー `*` の値である。閉じていない引用符と、閉じ引用符の直後に `.` 以外が続く書き方は、設定の読み込みで失敗する。囲んだ中の `"` はエスケープできない。

list の要素を選んだときの `key` は `0` から始まる番号、map のときの `key` はキー名である。`path` は `steps[0]` や `steps.login` のような位置である。`.` を含むキーは、`path` でも `steps[0].req."/v1/{id}.json".get` のように二重引用符で囲んで出す。

### 条件

書いた条件をすべて当て、1つでも外れると問題を報告する。

| 条件 | 問題を報告するとき |
| --- | --- |
| `exists: true` | `where` に合う値が1件も無い。このときは他の条件を見ない |
| `exists: false` | `where` に合う値が1件以上ある。このときは他の条件を見ない |
| `kind` | 値の型が違う。`mapping`、`sequence`、`string`、`number`、`bool`、`null` のどれかを書く。他の条件より先に見る |
| `equals` | 値が違う。`null` は YAML の null と比較できる |
| `not_equals` | 値が同じ |
| `matches` | 文字列か数値が、正規表現に一致しない |
| `not_matches` | 文字列か数値が、正規表現に一致する |
| `key_matches` | キーが正規表現に一致しない |
| `key_not_matches` | キーが正規表現に一致する |
| `one_of` | 値が一覧のどれとも違う |
| `min_len` | 文字列の文字数、sequence の件数、mapping の件数が小さい |
| `max_len` | 同じく、大きい |
| `forbid: true` | `where` に合った値がある。他の条件は見ない |

正規表現は Go の RE2 である。壊れていると、その runbook のルートに問題を報告する。

`kind` は、選んだ値の型を固定する。list 形式の `steps` を禁じるには、`select: steps` と `kind: mapping` を書く。`steps` が無いときは何も選ばないので、問題を報告しない。`steps` が無いことは `require-steps` が問題を報告する。`kind` の既定の文は「値の型が sequence で、mapping ではありません」のように、実際の型と期待した型を報告する。未知の型名は設定の読み込みで失敗する。

```yaml
rules:
  - id: steps-must-be-map
    severity: error
    check:
      select: steps
      kind: mapping
```

`key_matches` と `key_not_matches` は、選んだ値のキーを見る。map の `steps.*` では step 名、list の `steps.*` では `0` から始まる番号である。問題の位置はキーの行である。list にはキーのノードが無いので、値の行になる。既定のルールに step 名の規約はない。必要なプロジェクトが書く。既存の step 名は baseline で許容できる。

```yaml
rules:
  - id: step-name
    severity: warning
    message: "step 名 {{ .key }} が規約に合いません"
    check:
      select: steps.*
      key_matches: '^[a-z][a-z0-9-]*$'
```

`where` は、報告の前に値を絞る。一覧でも、mapping 1件でも書ける。複数あるときはすべてに合う値だけを残す。`where` に書けるのは `path`、`exists`、`kind`、`equals`、`matches` である。`path` は、選んだ値からの相対パスである。`select` と同じく、`.` を含むキーは二重引用符で囲む。`path` に `*` と `**` は書けない。`exists`、`forbid`、通常の報告のどれでも、`where` で残った値だけを見る。

```yaml
rules:
  - id: loop-until-with-test
    severity: warning
    message: "step {{ .key }} は loop.until と test を同時に持っています"
    check:
      select: steps.*
      where:
        - path: loop.until
          exists: true
        - path: test
          exists: true
      forbid: true
```

`where` の1件は、次のようにも書ける。

```yaml
where:
  path: test
  exists: true
```

`path` を `$.if` のように `$.` から始めると、選んだ値からの相対ではなく、runbook のルートから辿る。`$` だけならルートそのものである。選んだ値によらない条件なので、runbook ごとに1回だけ見る門として働く。1つでも合わないと、そのルールはその runbook の問題を報告しない。合えば、相対パスの条件で値を絞り、報告に進む。`exists: true` と組み合わせると、「トップレベルの `if` が無いのに `labels` が無い」のような、runbook の種類で変わる必須項目が書ける。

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

空なら、条件に応じた文を報告する。書いた場合は [Go の text/template](https://pkg.go.dev/text/template) である。使えるデータは次の4つである。未知の名前は空文字になる。

| 名前 | 中身 |
| --- | --- |
| `{{ .path }}` | `vars.password` や `steps[0]` |
| `{{ .key }}` | 最後のキー、または list の番号 |
| `{{ .value }}` | スカラーの文字列。mapping や sequence は空 |
| `{{ .rule }}` | ルールの `id` |

`exists: true` でパスが無いときの `path` は、存在する最も深い親である。`*` と `**` の手前で止まるので、`steps.*.**.timeout` が無いときは `steps` である。トップレベルが無いときは空である。このとき `value` は `null` である。
