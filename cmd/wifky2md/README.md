wifky2md
========
（[戻る](../../README.md)）


wifky の文法で書かれたテキストファイルを markdown 形式にコンバートして、標準出力へ出す

- ソースは UTF-8 であるものとする。
- 単機能すぎるので、基本的に使わない。**ほぼライブラリテスト用**

インストール
------------

```
go install github.com/hymkor/go-wifky/cmd/wifky2md@latest
```

実行
----

```
wifky2md {オプション} wifky-source.txt > markdown.md
```

- `-O` 標準出力に出さず、ソースの拡張子を .md にしたファイルとして生成する。
       `wifky2md -O *.txt` といった使い方を想定
- `-D` デバッグ出力