# ツール名: promp (読み方: プロンプ)

## このツールは何？ (目的)
* LLMのWeb UIをコーディングエージェントとして活用するための支援機能を提供する。

---

## インストール

### 前提条件

- Go 1.21以上（ソースからビルドする場合）

### ビルド済みバイナリを使用する場合（推奨）

[Releases](https://github.com/mas-matsushitax/promp/releases) ページからお使いのOSに合ったバイナリをダウンロードし、PATHの通ったディレクトリに配置してください。

**Linux (amd64)**
```bash
curl -L https://github.com/mas-matsushitax/go-promp/releases/latest/linux/promp
chmod +x promp
# PATHの通ったディレクトリに配置（パスは例）
sudo mv promp /usr/local/bin/
```

**Windows (amd64)**
```bash
curl -L https://github.com/mas-matsushitax/go-promp/releases/latest/windows/promp.exe
```

---

## コマンド仕様

### 基本コマンド:
`promp [sub_command] [arguments] --options`

---

### 初期化
カレントフォルダにprompで使用するファイルやフォルダを追加する

* **コマンド:** `promp init`
* **引数 (Arguments):**
    * なし
* **オプション (Options):**
    * なし
* **実行例:**
    ```sh
    # 基本的なファイル／フォルダを作成
    promp init
    ```
* **仕様:**

    カレントフォルダに以下のフォルダ／ファイルを配置します。
    
    (D)-> フォルダ (F)-> ファイル
    ```
    .promp-template(D)
    L default.txt(F)
    L spec.txt(F)
    .gitignore(F)
    ```

    .gitignoreの中身は以下。既存の.gitignoreがあれば、以下の行を追記します。
    ```
    # for promp
    .promp-out
    .promp-in
    ```

    すでにカレントフォルダに一つ以上のファイルやフォルダが存在する場合は、作成・追記対象を表示し、ユーザーに処理続行の確認を求めます。

---

### 出力
プロンプトを出力する

* **コマンド:** `promp out ["既存ファイルパス" ...]`
* **引数 (Arguments):**
    * `"既存ファイルパス"`: プロンプトに加えたいファイルパス。複数可、ワイルドカード可。省略可。
* **オプション (Options):**
    * `-t, --template <テンプレート名>`: (任意) プロンプト作成時のテンプレート名を指定（デフォルト: `default`）。
    * `-e, --exclude <パターン>`: (任意, 複数指定可) 除外するファイルパターンを指定。ワイルドカード可。
* **実行例:**
    ```sh
    # カレント配下のすべての.pyファイルをプロンプトに加える
    promp out ./**/*.py

    # 特定テンプレートを使用し、node_modules配下は除外
    promp out ./src/**/*.ts -t mytemplate -e "**/node_modules/**"
    ```
* **仕様:**
    
    - テンプレートは `.promp-template/<テンプレート名>.txt` を使用します。存在しない場合はエラーになります。
    - 引数が指定されていない場合、既存ファイルの埋め込みは行わず、テンプレートのみで出力します（注意メッセージを表示）。
    - パターン展開後の対象ファイルから、以下を除外します。
        1. `.gitignore` のルールで無視されるファイル
        2. `-e/--exclude` で指定したパターンに一致するファイル
    - 各ファイルは以下のヘッダー付きで埋め込みます（相対パス）。
        ```
        ---- パス/to/file ----
        ファイルの内容
        ```
    - 出力先: `.promp-out/out-YYYYMMDD-HHMMSS.txt`
    - 同時に、LLMの出力を貼り付ける空ファイルを作成: `.promp-in/in-YYYYMMDD-HHMMSS.txt`

---

### 適用
LLMが出力した**JSON差分形式**のファイルをカレントフォルダに適用する

* **コマンド:** `promp apply ["LLMからの出力ファイルパス"]`
* **引数 (Arguments):**
    * `"LLMからの出力ファイルパス"`: (任意) LLMが出力したファイル。省略時は`.promp-in/`内の最新ファイルを自動選択。
* **オプション (Options):**
    なし
* **実行例:**
    ```sh
    # 最新のLLMの出力を自動で適用する
    promp apply

    # 特定のファイルを指定して適用する
    promp apply .promp-in/in-20250927-190721.txt
    ```
* **仕様:**
    
    - 指定（または自動選択）したファイルを読み込み、以下の手順でJSONを抽出します。
        1. まず ```json ～ ``` のコードブロックがあれば、その内部のみを抽出。
        2. なければファイル全体をJSONとして解釈。
    - ノーブレークスペース（U+00A0）を通常のスペース（U+0020）に置換してからJSONを解析します。
    - `{"changes": [...]}` の配列を走査し、各変更を一覧表示してユーザーに最終確認後、順に適用します。
        - `operation: create` 新規作成（親ディレクトリが無ければ作成）。既存の場合はスキップ。
        - `operation: update` 上書き更新（ファイルが無ければ警告の上で新規作成）。
        - `operation: delete` 削除（存在しなければ警告）。

#### JSON差分形式（適用対象フォーマット）

以下の形式で出力されたJSONを適用します。`content` はファイル全文を文字列として格納してください（改行は `\n`）。

```json
{
  "changes": [
    {
      "file_path": "src/new_feature.py",
      "operation": "create",
      "content": "def new_function():\n    pass\n"
    },
    {
      "file_path": "main.py",
      "operation": "update",
      "content": "import src.new_feature\n\nsrc.new_feature.new_function()\n"
    },
    {
      "file_path": "docs/old_spec.txt",
      "operation": "delete"
    }
  ]
}
```

---

### クリーンアップ
一時ディレクトリを削除する

* **コマンド:** `promp clear`
* **引数/オプション:** なし
* **仕様:**
    - `.promp-in` と `.promp-out` ディレクトリを削除対象として検出し、対象が存在する場合のみ一覧表示して確認後に削除します。

---

### バージョン確認

* **コマンド:** `promp version`
* **引数/オプション:** なし
* **実行例:**
    ```sh
    promp version
    # 1.0
    ```

---

## 使用技術
* **言語:** Go
* **主要ライブラリ:**
    * [cobra](https://github.com/spf13/cobra) — CLIフレームワーク
    * [fatih/color](https://github.com/fatih/color) — ターミナルカラー出力
    * [bmatcuk/doublestar](https://github.com/bmatcuk/doublestar) — globパターンマッチ
    * [sabhiram/go-gitignore](https://github.com/sabhiram/go-gitignore) — .gitignoreルール解析

---

## 開発・ビルド

```bash
# 依存関係の取得
go mod tidy
```

Windows と Linux 向けバイナリを同時にビルドするスクリプトを用意しています。
ビルド成果物は `releases/latest/windows/` および `releases/latest/linux/` に出力されます。

**Windows (PowerShell)**
```powershell
.\build.ps1
```

**Linux (bash)**
```bash
chmod +x build.sh
./build.sh
```
