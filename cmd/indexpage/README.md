indexpage
=========
（[戻る](../../README.md)）

目次ページを作る

インストール
------------

```
go install github.com/hymkor/go-wifky/cmd/indexpage@latest
```

実行
----

```
indexpage {オプション…} (wifky2fsの出力先ディレクトリ) > (作品ページ名).md
```

### オプション

- `-r`： 更新時間降順でソートする（指定しない時はファイル名の昇順）
- `-utc`： 時刻表現に UTC を使う