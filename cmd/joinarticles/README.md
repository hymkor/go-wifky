joinarticles
============
（[戻る](../../README.md)）

markdown ファイルを連結します。ただし、引数で指定したファイル全てではなく、指定したファイル名のうち、最後から5件までを採用します。
これは主に「にっきプラグイン」の表紙ページを再現するために使います。

インストール
-----------

```
go install github.com/hymkor/go-wifky/cmd/joinarticles@latest
```

実行
----

- `-n` 記事数（デフォルト: 5）

使用例
------

```
joinarticles (2*.md FrontPage.md > README.md
```
