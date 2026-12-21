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
- パックの追加（ディレクトリ、`.mcpack`、`.mcaddon`、`.zip`）と、追加時の更新候補検知・確認付き置換
- 更新時の旧パック退避（`delpacks/updates/`）
- パックディレクトリ名のリネーム
- UUID列、ディレクトリ名列、システムパック表示の切り替え

配信元URLを自動確認する機能は未実装です。更新ファイルは手動で取得してパスを指定してください。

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
- ✅ パックの更新（ローカルファイルから追加時に検知し、確認後に置換）
- ❌ 配信元URLからの更新確認（手動で取得したファイルのみ対応）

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
| `A` | パスを入力してサーバ全体へパックを追加（一覧を`↑↓`で選択、`Tab` でパス補完） |
| `a` | パスを入力してワールド配下へパックを追加（一覧を`↑↓`で選択、`Tab` でパス補完） |
| `Esc` / `Ctrl+C` | 終了（パック追加入力中・更新確認中は `Esc` でキャンセル） |

パック一覧が画面の高さに収まらない場合は、選択中の行に追従してスクロールし、画面下部のパックステータス集計（BehavierPacks / ResourcePacks）を常に表示します。

削除時は、通常はサーバディレクトリ配下の`delpacks/<server|world>/<behavior_packs|resource_packs>/`へ、パック名に日付（`yyMMdd`）と連番を付けた名前で退避します。`--force-delete`を指定した場合は、`delpacks/`へ退避せず完全に削除します。

パックの追加では、ディレクトリまたは`.mcpack`、`.mcaddon`、`.zip`ファイルへのパスを入力します。`A` / `a`を押すとパック一覧の代わりにファイル一覧が表示され、`↑↓`で候補を選んで入力を補えます。手入力もそのまま利用でき、`Tab`によるパス補完も引き続き使えます。

- 一覧は入力欄のディレクトリ部分に追従します。入力が空のときは起動時のカレントディレクトリを表示します（`~`はホームディレクトリに展開）。
- 一覧には`../`、ディレクトリ、`.mcaddon` / `.mcpack` / `.zip`ファイル（拡張子の大文字小文字は区別しません）を表示します。
- シンボリックリンクはリンク先を辿って判定します。
- `Enter`で選択中のディレクトリへ移動します。選択していない状態で`Enter`を押すと、入力欄のパスを追加します（移動直後にそのディレクトリ全体を取り込むこともできます）。
- 文字を入力するとカーソル選択は解除され、入力内容に合わせて一覧が更新されます。

アーカイブ内の複数パックも追加でき、アーカイブの中にさらにアーカイブが含まれている場合も再帰的に展開して取り込みます。1つのアーカイブに含まれるファイル数は100,000ファイルが上限です。

インストール先のフォルダ名は次のルールで決まります。

- アーカイブ内に`manifest.json`を含むパック用フォルダがある場合は、そのフォルダ名をそのまま使用します（例: `Dimz's Armor HUD v1.0.2 (BP)`）。
- `.mcpack`の直下に`manifest.json`がある場合は、アーカイブのファイル名から拡張子を除いた名前を使用します（例: `Vanilla-Hammers-v3.1.1-Behavior-By-DARKLEXx`）。
- `.mcaddon`内の`behaviors.mcpack` / `resources.mcpack`のように汎用的な名前の`.mcpack`は、外側アーカイブのファイル名に`_BP` / `_RP`を付けた名前を使用します（例: `Better-on-Bedrock-v1.2.0_BP` / `Better-on-Bedrock-v1.2.0_RP`）。
- 1回の取り込み内でフォルダ名が重複する場合は、解決済みの表示名を使い、それも重複する場合はフォルダ名の末尾にUUIDの先頭8文字を付けます。
- 更新時は既存のフォルダ名を維持します。

取り込み候補が既存パックと以下の条件で一致した場合は、更新候補として扱います。

- 同一種別（BP/RP）かつ同一UUID
- UUIDが異なる場合は、同一種別かつ`manifest.json`の名前またはフォルダ名が一致し、対象が一意に決まる場合（確認画面にUUID変更と表示）

更新候補がある場合は、適用前に更新/追加の内容、旧→新バージョン、一致理由、同一バージョン/ダウングレード、フォルダ名維持などの確認画面を表示します。`Y`で適用、`N`または`Esc`でキャンセルします。`.mcaddon`にBPとRPが含まれる場合など複数パックがある場合も、1回の確認で一括して処理します。

- 更新時は旧パックを`delpacks/updates/<timestamp>/<server|world>/<behavior_packs|resource_packs>/<フォルダ名>`へ退避し、旧フォルダ名を維持したまま新しい内容で置き換えます。
- 更新前の有効（ON）/無効（OFF）状態は引き継がれ、`world_*_packs.json`も新しいUUID/バージョンに合わせて保存されます。
- 一致候補が複数ある場合、DUP/ERROR/SYSTEMパックが対象になる場合は、安全のため中止します。
- `--force-delete`は削除専用です。更新時の旧パックは常に`delpacks/updates/`へ退避されます。
- ネットワーク上の配信元確認は行いません。更新ファイルは手動で取得してパスを指定してください。

### 保存の挙動

- パックの有効 / 無効の切り替え（`Space`）とパックの追加・更新（`A` / `a`）は、変更後すぐに`world_behavior_packs.json` / `world_resource_packs.json`へ保存されます。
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
    A: 追加操作（`A` / `a`）で同じ種別・同一UUIDの既存パックと一致した場合は、更新候補として確認画面が表示されます。`Y`で旧パックを退避して置き換え、`N`でキャンセルできます。
*   **Q: パックの移動・削除・リネームは可能ですか？**
    A: はい、TUI操作を通じて可能です。

## ドキュメントについて
本ドキュメントは現在整備中です。すべてのCLIフラグの詳細情報や補足事項は、ソースコード（`internal/config.go`など）を参照するか、追記更新を行います。