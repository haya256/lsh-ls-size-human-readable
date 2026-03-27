# lsh

`ls -lh` 相当のことを PowerShell で手軽にやるための Windows 用コマンドラインツール。
ファイルサイズを B / KB / MB / GB で自動変換して表示します。

## 表示例

```
drwxr-xr-x  Documents/                              2026-03-20
drwxr-xr-x  Projects/                               2026-03-25
-rw-r--r--  report.pdf                         1.2M  2026-03-27
-rw-r--r--  memo.txt                            340B  2026-03-25
```

## 特徴

- ディレクトリを先に、ファイルを後に表示
- サイズを自動で B / K / M / G に変換
- 更新日時を表示
- ドットファイル（隠しファイル）は非表示

## インストール

WSL2 上でビルドして Windows に配置します。

```bash
# ビルド
GOOS=windows GOARCH=amd64 go build -o lsh.exe main.go

# Windows の PATH が通ったフォルダにコピー
cp lsh.exe /mnt/c/Users/<ユーザー名>/bin/
```

## 使い方

```powershell
lsh               # カレントディレクトリを表示
lsh C:\Users\...  # パス指定も可能
```

## 開発環境

- Go 1.21+
- WSL2 / Ubuntu でビルド → Windows 11 で使用

## ライセンス

MIT
