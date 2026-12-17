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

今後の目標は、パックの更新の実装です。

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

リリースページから、ご利用のアーキテクチャ用のzipファイルをダウンロードしてください（linux amd64 / arm64 用を用意しています）。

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

### バージョンの確認

`-version`フラグでバージョンとコミットハッシュを確認できます。

```console
$ bdspackman -version
bdspackman 1.0.0 (commit: abc1234)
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
| `Space` | 選択中のパックの有効 / 無効切り替え（即座に保存） |
| `Ctrl+↑` / `Ctrl+↓` | 選択中のパックの適用順を入れ替え（`Enter` → `Y` で保存） |
| `Enter` | 変更内容の保存確認へ進む（`Y` で保存 / `N` でキャンセル） |
| `M` / `m` | 選択中のパックをサーバ全体 / ワールド配下のパックディレクトリ間で移動 |
| `D` / `d` | 選択中のパックの削除確認へ進む（`Y` で削除 / `N` でキャンセル） |
| `R` / `r` | 選択中のパックディレクトリ名をリネーム（`Enter` で確定 / `Backspace` で1文字削除 / `Esc` でキャンセル） |
| `A` | パスを入力してサーバ全体へパックを追加（`Tab` でパス補完） |
| `a` | パスを入力してワールド配下へパックを追加（`Tab` でパス補完） |
| `Esc` / `Ctrl+C` | 終了（パック追加入力中は `Esc` で追加をキャンセル） |

削除時は、通常はサーバディレクトリ配下の`delpacks/<server|world>/<behavior_packs|resource_packs>/`へ、パック名に日付（`yyMMdd`）と連番を付けた名前で退避します。`--force-delete`を指定した場合は、`delpacks/`へ退避せず完全に削除します。

パックの追加では、ディレクトリまたは`.mcpack`、`.mcaddon`、`.zip`ファイルへのパスを入力します。アーカイブ内の複数パックも追加でき、アーカイブの中にさらにアーカイブが含まれている場合も再帰的に展開して取り込みます。1つのアーカイブに含まれるファイル数は100,000ファイルが上限です。追加先に同種かつ同一UUIDのパック、または同名のディレクトリが存在する場合は、安全のため追加を中止します。

### 保存の挙動

- パックの有効 / 無効の切り替え（`Space`）とパックの追加（`A` / `a`）は、変更後すぐに`world_behavior_packs.json` / `world_resource_packs.json`へ保存されます。
- パックの適用順の入れ替え（`Ctrl+↑` / `Ctrl+↓`）や削除（`D`）で生じた変更は、`Enter` → `Y`による保存確認を行うまでファイルへ反映されません。
- 移動（`M`）とリネーム（`R`）はファイルシステム上に即座に反映されます。`world_*_packs.json`はパックをUUIDで管理するため、これらの操作自体の追加の保存は不要です。
- `--worldjson-dir`または`--worldjson-prefix`を指定した場合、保存（自動保存を含む）は実際の`world_*_packs.json`を更新せず、指定したディレクトリ / プレフィックス付きのファイルへエクスポートします。

## ステータスについて

パック一覧の`Status`列には、以下のステータスが表示されます。

| ステータス | 意味 |
| --- | --- |
| `ON` | `world_*_packs.json`に記載されており、有効なパック |
| `OFF` | 無効なパック |
| `DUP` | サーバ全体とワールド配下の両方に同一UUIDのパックが存在するサーバ側パック。有効 / 無効の切り替えや移動はできません |
| `ERROR` | `manifest.json`の読み込みまたは検証に失敗したパック、または同一の場所・種別内に同一UUIDのパックが重複存在するパック |
| `SYSTEM` | Bedrockのシステムパック。`-systempack`指定時のみ表示されます。移動・削除・リネームはできません |

有効 / 無効の判定は、`world_*_packs.json`のエントリのバージョンと、ディスク上のパックのバージョンを比較することで行われます。ディスク上のパックのバージョンがエントリより古い（エントリのバージョンが新しい）場合は`OFF`として扱われます。

## パック一覧の並び順について

- `OFF`のパックが先頭に表示され、場所（World → Server）、種別（BP → RP）、表示名、バージョン、ディレクトリ名の順に並びます。
- `ON`のパックは`world_behavior_packs.json` / `world_resource_packs.json`の記載順（= 適用順）を維持します。
- その後、`DUP`、`ERROR`、`SYSTEM`のパックの順に表示されます。

## manifest.jsonの読み込みについて

- `manifest.json`にはJSON仕様外のコンテンツも許容します。`//`行コメントと`/* */`ブロックコメントは、パース前に自動的に除去されます。
- JSONとしてパースできない場合でも、`name` / `uuid` / `version` / `modules`の各フィールドを文字列として抽出して読み込むフォールバックがあります。
- `version`は`[major, minor, patch]`の配列形式、ドット区切りの`major.minor.patch`形式、クォート付き文字列の`"1.0.2"`形式に対応します。

## 言語指定について

`-lang`フラグ（デフォルト`ja_JP`）は、パックの表示名の解決に使用されます。パックの`manifest.header.name`がローカライズキー（`.`を含む文字列）の場合、以下の順序で表示名が解決されます。

1. `texts/<言語コード>.lang`
2. `texts/en_US.lang`
3. いずれにも見つからない場合は、キーそのものが表示されます

## FAQ
*   **Q: 同一UUIDのパックが既に存在する場合、追加はできますか？**
    A: いいえ、安全のため追加は中止されます。
*   **Q: パックの移動・削除・リネームは可能ですか？**
    A: はい、TUI操作を通じて可能です。

## ドキュメントについて
本ドキュメントは現在整備中です。すべてのCLIフラグの詳細情報や補足事項は、ソースコード（`internal/config.go`など）を参照するか、追記更新を行います。