# dotnet-compete

AtCoder の C# 解答を VS Code で書き、サンプルを一括テストするための Go 製 CLI です。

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
dotnet compete fetch a
code .
```

開いている VS Code が変更前の Path を使っている場合は全ウィンドウを終了してから起動してください。
`dotnet compete` と `dotnet-compete` は同じ CLI を呼び出します。

## VS Code

コンテストのフォルダーを開き、対象の `A/Program.cs` などを保存してから操作します。
初回に構成を聞かれたら `compete: active problem` を選択します。

| 操作 | 動作 |
| --- | --- |
| F5 | Debug ビルドしてデバッグ。統合ターミナルに入力 |
| Ctrl + F5 | 同じ構成でデバッガなしで実行 |
| Ctrl + Shift + B | Release ビルドして全サンプルをテスト |
| タスクの実行 → compete: fetch | 開いている問題の公開サンプル取得 |
| Ctrl + K → Ctrl + 8 | region をまとめて折り畳む |

各問題に独立した Main.csproj を生成します。提出するのは Program.cs だけです。
初期コードは整数を1つ読みそのまま出力する動作確認用です。問題に合わせて書き換えてください。
`new` の実行場所に `template.cs` を置くと全問題の初期コードを差し替えられます。
既存のコンテストフォルダーは上書きしません。

## CLI

```sh
dotnet compete new abc350 ABCD   # A〜D を作成。省略時は A〜G
cd abc350
dotnet compete fetch a           # abc350_a を取得。第2引数でタスクIDを指定可
dotnet compete run a             # 標準入力から実行
dotnet compete run a 2           # A/test/2.in で実行
dotnet compete test a            # A/test/*.in と対応する .out を照合
dotnet compete test a 2          # 2番だけ照合
dotnet compete build a           # Debug ビルド
```

- fetch は公開ページ専用です。既存のファイルを保持します。ログインが必要な場合は A/test/1.in と A/test/1.out のように手動で保存してください。自動提出は行いません。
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
メンテナーが v0.1.0 のような vX.Y.Z タグを push すると GitHub Release を作成します。
