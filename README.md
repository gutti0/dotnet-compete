# dotnet-compete

AtCoder の C# 解答を VS Code で書き、サンプルを一括テストするための Go 製 CLI です。

## Chrome 連携の試験版（Windows x64）

このブランチの [Actions](https://github.com/gutti0/dotnet-compete/actions/workflows/build.yml?query=branch%3Afeature%2Fchrome-bridge) から `windows-x64` を取得し、中の ZIP も展開します。通常版と別のフォルダーに置いてください。試験版は `update` 対象外です。

1. Chrome で `chrome://extensions` を開き、デベロッパーモードを有効にします。「パッケージ化されていない拡張機能を読み込む」で展開した `chrome` フォルダーを選択します。拡張を固定して、表示された32文字の拡張IDをコピーします。
2. 展開先の PowerShell で以下を実行します。IDは自分の拡張のものに置き換えてください。
3. 普段の Chrome で AtCoder にログインして参加登録を済ませます。CLI が開いたページで、必要な認証を手動で完了してから拡張をクリックします。別の既定ブラウザーが開いた場合は、CLI が表示した URL を Chrome で開きます。

```powershell
$cli = (Resolve-Path .\dotnet-compete.exe).Path
& $cli chrome install YOUR_EXTENSION_ID
# 解答の親ディレクトリに移動してから実行
& $cli new abc350 --chrome
# 問題一覧で拡張をクリック。生成完了後に移動
cd abc350
& $cli fetch a --chrome   # 個別に取得する場合。問題ページでクリック
& $cli submit a --chrome  # 提出ページでクリック。送信は手動
```

- `--chrome` は毎回指定します。省略時は従来の処理です。VS Code には新規作成時に `compete: chrome fetch` と `compete: chrome submit` を追加します。タスクで試験版を使うには、試験版のフォルダーを Path の先頭に置いて VS Code を起動してください。
- 提出時はコマンド開始時点の保存済み Program.cs を渡します。拡張でクリップボードを上書きします。C# を選択し、空のエディターに入力するボタンか Ctrl+V を使ってください。問題・言語・コードを確認して公式画面から手動で提出します。クリップボード履歴や同期の設定にご注意ください。
- 拡張はクリックした AtCoder タブで動作します。一括取得時は全問題ページを同じサイトから読み込みます。CLI に渡すのは操作種別、コンテストと問題の識別情報、サンプル入出力です。Cookie、認証トークン、ページの HTML は渡しません。CLI は同一 Windows ユーザーの名前付きパイプで1操作だけ待ち受けます。5分でタイムアウトします。
- `chrome install` は現在のユーザーの Chrome Native Messaging 登録と `%APPDATA%\dotnet-compete\chrome-host.json` を作成します。exe を移動した場合や拡張IDが変わった場合は再登録します。解除時は `& $cli chrome remove` を実行して Chrome から拡張を削除します。
- 自動提出は行いません。認証やコンテスト中の実環境での動作は未検証です。従来の機能については以下を参照してください。

## Windows x64 で始める

.NET 10 SDK と VS Code の C# 拡張（C# Dev Kit に同梱）を用意します。
[Actions](https://github.com/gutti0/dotnet-compete/actions/workflows/build.yml) の成功したビルドから
`windows-x64` を取得して中の ZIP を展開します。タグ版は [Releases](https://github.com/gutti0/dotnet-compete/releases) に掲載されます。

`dotnet-compete.exe` のあるフォルダーをユーザー環境変数 Path に追加し、VS Code とターミナルを再起動します。
PowerShell で一時的に試す場合は、展開先で次を実行します。

```powershell
$env:Path = "$PWD;$env:Path"
dotnet compete version
dotnet compete new abc350
cd abc350
code .
```

開いている VS Code が変更前の Path を使っている場合は全ウィンドウを終了してから起動してください。
`dotnet compete` と `dotnet-compete` は同じ CLI を呼び出します。

## 全問の準備とテンプレート

`new abc350` は AtCoder の問題一覧と全問題ページを読み、各問の Program.cs・Main.csproj・全サンプル入出力と、問題へのリンク集 TASKS.md を生成します。問題文の全文は保存しません。公開アクセスできない場合は専用ブラウザーを使用します。問題IDは各フォルダーの .task-id に記録し、提出にも使います。

```powershell
dotnet compete template set "D:\競プロ\My Library.cs"
dotnet compete template show
dotnet compete new abc350
dotnet compete new abc351 --template ".\Other.cs"
dotnet compete new abc352 --offline
dotnet compete template reset
```

登録時に保存するのは元ファイルの絶対パスだけです。UTF-8 の単一ファイルを指定してください。生成時に元ファイルの最新の内容を各問の Program.cs にコピーします。生成後に元ファイルを編集しても既存の解答は変わりません。

優先順は `--template` → 登録済みパス → 実行場所の template.cs → 内蔵テンプレートです。登録済みファイルが移動した場合は再登録か reset を行ってください。reset は登録だけを解除します。

開始前や通信できない場合は `--offline` で A〜G を作成できます。作成済みのフォルダーでは `fetch a` などで個別に取得してください。new は既存ディレクトリを上書きしません。

## Windows x64 版の更新

v0.1.0 からは一度だけ手動で最新版に入れ替えてください。v0.2.0 以降は以下のコマンドを利用できます。

```powershell
dotnet compete update --check
dotnet compete update
```

GitHub Releases の最新安定版が新しい場合、公開された SHA256SUMS と ZIP を照合し、実行中の exe を置き換えます。インストール先への書き込み権限が必要です。登録設定と生成済みのファイルはそのままです。

## 開催中のコンテストと提出

Chrome または Edge も必要です。通常のブラウザーとは別のプロファイルを使用します。
事前に AtCoder で参加登録を済ませてください。

```powershell
dotnet compete login
# コンテストのフォルダーで実行
dotnet compete live a
dotnet compete test a
dotnet compete preview a
dotnet compete submit a
```

- 起動したブラウザーで atcoder.jp にログインします。ログイン待ちの制限は5分です。ログイン状態を保持したい場合はサイトのログイン維持設定を利用してください。認証が切れた場合は再ログインします。
- Windows の専用プロファイルは `%APPDATA%\dotnet-compete\browser` です。共有や Git への追加は避けてください。利用後にログイン情報を消すには専用ブラウザーの終了後、このディレクトリを削除します。ブラウザーを指定するには環境変数 `DOTNET_COMPETE_BROWSER` に実行ファイルのフルパスを設定してください。
- `fetch` は公開アクセス失敗時にブラウザーに切り替えます。`live` は最初から専用ブラウザーを使います。いずれも既存サンプルは保持します。取得できない場合は手動で A/test/1.in と A/test/1.out を保存できます。
- `preview` は提出フォームと通常版 C#（非 AOT）の言語を確認します。ソースコードは送信しません。`submit` は保存済みの Program.cs のみを対象に、ターミナルに `yes` と入力すると一度だけ送信します。テストは別途実行してください。結果が不明な場合、再送前に必ず AtCoder の「自分の提出」を確認してください。
- 問題IDを上書きするには `dotnet compete submit a abc001_1` のように第2引数でタスクIDを指定してください。fetch / live / preview も同様です。指定は保存されません。
- 専用ブラウザーは一度に1コマンドで使用します。サイト側のフォーム・認証仕様の変更によって動作しない場合があります。

## VS Code

コンテストのフォルダーを開き、対象の `A/Program.cs` などを保存してから操作します。
初回に構成を聞かれたら `compete: active problem` を選択します。

| 操作 | 動作 |
| --- | --- |
| F5 | Debug ビルドしてデバッグ。統合ターミナルに入力 |
| Ctrl + F5 | 同じ構成でデバッガなしで実行 |
| Ctrl + Shift + B | Release ビルドして全サンプルをテスト |
| タスクの実行 → compete: fetch / live | サンプル取得 |
| タスクの実行 → compete: preview / submit | 提出先確認 / 確認付き提出 |
| Ctrl + K → Ctrl + 8 | region をまとめて折り畳む |

各問題に独立した Main.csproj を生成します。提出するのは Program.cs だけです。
初期コードは整数を1つ読みそのまま出力する動作確認用です。問題に合わせて書き換えてください。
既存のコンテストフォルダーは上書きしません。

## CLI

```sh
dotnet compete new abc350 ABCD   # A〜D のみ取得。省略時は全問
cd abc350
dotnet compete fetch a           # abc350_a を取得。第2引数でタスクIDを指定可
dotnet compete run a             # 標準入力から実行
dotnet compete run a 2           # A/test/2.in で実行
dotnet compete test a            # A/test/*.in と対応する .out を照合
dotnet compete test a 2          # 2番だけ照合
dotnet compete build a           # Debug ビルド
```

- test は1回ビルドし、ケースごとに別プロセスで実行します。空白区切りで完全一致を判定します。許容誤差、複数正解、対話問題には対応しません。ローカル制限は起動込みで各3秒、標準出力1 MiBです。失敗やケースなしの場合は終了コード1です。
- C# 13、net10.0 を使用します。ジャッジと利用可能なAPIや実行時間が異なる場合があります。

## 開発と配布

Go 1.25.5 以降でリポジトリのルートから実行します。

```sh
go test ./...
go vet ./...
go install .
```

Go のインストール先（通常は GOPATH/bin）を Path に追加してください。.NET SDK がない場合は結合テストがスキップされます。
GitHub Actions では Windows と Linux でテストし、Windows x64 の ZIP と SHA256SUMS を生成します。
メンテナーが vX.Y.Z タグを push するか、main の先頭コミットのメッセージを「Release vX.Y.Z」の1行だけにして push すると、テスト成功後に GitHub Release を作成します。X、Y、Z は数字です。
