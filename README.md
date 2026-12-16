# bdspackman

Minecraft Bedrock Dedicated Serverでビヘイビアパック / リソースパックを管理するためのTUIツールです。

## どんなツール？

TUIでMinecraft Bedrock版の各種パックを管理できます。

- サーバ全体の`behavior_packs` / `resource_packs`と、ワールド配下の`behavior_packs` / `resource_packs`の4ディレクトリにあるパックを一覧表示
- `world_behavior_packs.json` / `world_resource_packs.json`の更新
- `--worldjson-prefix`や`--worldjson-dir`を使った`world_*_packs.json`の別名・別ディレクトリ出力
- `--format`を使ったパック一覧のCSV / JSON出力（標準出力へ出力して即終了）
- 一覧にあるパックの有効 / 無効切り替え
- パックの適用順の入れ替え
- パックをサーバ全体のパックディレクトリとワールド配下のパックディレクトリの間で移動
- パックの削除（通常は`delpacks/`へ退避、`--force-delete`指定時は完全削除）
- パックディレクトリ名のリネーム
- UUID列、ディレクトリ名列、システムパック表示の切り替え

今後の目標は、パックの追加と更新の実装です。

## 動作確認済み環境

- Ubuntu 24.04 (amd64)

## 現在の実装状況

- ✅ パックの一覧表示
- ✅ `world_(behavior/resource)_packs.json`の更新/エクスポート
- ✅ パックの有効化 / 無効化
- ✅ パックの適用順の入れ替え
- ✅ パックのサーバ/ワールド間移動
- ✅ パックの削除
- ✅ パックディレクトリのリネーム
- ✅ パック一覧のCSV / JSON出力
- ✅ パックの追加（ディレクトリ、`.mcpack`、`.mcaddon`、`.zip`）
- ❌ パックの更新

## 使い方

リリースページからzipファイルをダウンロードしてください。

解凍すると実行ファイルができるので、PATHが通っている場所に移動し、Minecraft Bedrock Dedicated Serverを実行しているユーザが実行できるようにしてください。

```console
$ bdspackman --help
Usage of bdspackman:
  -dirname
        Show directory name column
  -force-delete
        Delete packs permanently instead of moving them to delpacks.
  -format string
        Print the pack list to stdout in the specified format (csv or json) and exit
  -lang string
        Language code (default "ja_JP")
  -serverdir string
        Bedrock Dedicated Server directory (default ".")
  -systempack
        Show system packs
  -uuid
        Show UUID column
  -version
        show version
  -world string
        World name. If omitted, level-name in server.properties is used.
  -worldjson-dir string
        Directory to export world pack json files
  -worldjson-prefix string
        Prefix added to exported world pack json filenames
```

### 起動例

```console
# カレントディレクトリをサーバディレクトリとして起動します。
# --worldを省略した場合はserver.propertiesのlevel-nameを使用します。
bdspackman

# サーバディレクトリとワールド名を明示して起動します。
bdspackman -serverdir /opt/minecraft-bedrock-server -world "Bedrock level"

# UUID列とディレクトリ名列を表示します。
bdspackman -uuid -dirname

# 保存時に現在のworld_*_packs.jsonを直接更新せず、指定ディレクトリへprefix付きで出力します。
bdspackman -worldjson-dir ./exports -worldjson-prefix test-

# パック一覧をCSVまたはJSONで標準出力へ出力して終了します。
bdspackman -serverdir bedrock01 -dirname -format csv
bdspackman -serverdir bedrock01 -format json
```

### TUIの主なキー操作

| キー | 操作 |
| --- | --- |
| `↑` / `↓` | カーソル移動 |
| `Space` | 選択中のパックの有効 / 無効切り替え |
| `Ctrl+↑` / `Ctrl+↓` | 選択中のパックの適用順を入れ替え |
| `Enter` | 変更内容の保存確認へ進む |
| `M` | 選択中のパックをサーバ全体 / ワールド配下のパックディレクトリ間で移動 |
| `D` | 選択中のパックの削除確認へ進む |
| `R` | 選択中のパックディレクトリ名をリネーム |
| `A` | パスを入力してサーバ全体へパックを追加 |
| `a` | パスを入力してワールド配下へパックを追加 |
| `Esc` / `Ctrl+C` | 終了 |

削除時は、通常はサーバディレクトリ配下の`delpacks/`へパックを移動します。`--force-delete`を指定した場合は、`delpacks/`へ退避せず完全に削除します。

パックの追加では、ディレクトリまたは`.mcpack`、`.mcaddon`、`.zip`ファイルへのパスを入力します。アーカイブ内の複数パックも追加できます。追加先に同種かつ同一UUIDのパック、または同名のディレクトリが存在する場合は、安全のため追加を中止します。

## FAQ
*   **Q: 同一UUIDのパックが既に存在する場合、追加はできますか？**
    A: いいえ、安全のため追加は中止されます。
*   **Q: パックの移動・削除・リネームは可能ですか？**
    A: はい、TUI操作を通じて可能です。

## ドキュメントについて
本ドキュメントは現在整備中です。すべてのCLIフラグの詳細情報や補足事項は、ソースコード（`internal/config.go`など）を参照するか、追記更新を行います。