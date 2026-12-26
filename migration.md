wifky コンテンツのHTML化の手順例
================================
（[戻る](README.md)）

## (1) wifky のデータディレクトリをダウンロードする

```
mkdir index.dat
rclone copy sakura:./www/index.dat ./index.dat
```

- `sakura` は事前に rclone config で設定した接続先名。
- 別に rclone でなくとも、タイムスタンプを維持できるツールなら大丈夫
- FTP の場合は、バイナリ転送すること

## (2) タイムスタンプをセーブ（任意）

```
stamp ./index.dat > timestamp.txt
```

- 別に再ダウンロードしても構わない
- 戻す時は ``stamp < timestamp.txt`` (カレントディレクトリはセーブ時と一致させておくこと）

## (3) wifky のデータディレクトリ → markdownファイル等一式

```
wifky2fs -menubar "[FrontPage](README.md) [Index](IndexPage.md) [Recent](RecentPage.md)" -utc -eucjp $(DATDIR) $(MDDIR)
joinarticles $(MDDIR)/(2*.md $(MDDIR)/FrontPage.md > $(MDDIR)/README.md
indexpage -utc $(MDDIR) > $(MDDIR)/IndexPage.md
indexpage -utc -r $(MDDIR) > $(MDDIR)/RecentPage.md
```

- `$(DATDIR)` … wifky のデータディレクトリ(wifky.dat)をダウンロードした場所
- `$(MDDIR)` … GitHub 向け markdownファイル置き場

## (4) markdownファイル等一式 → HTMLファイル群一式 

```
for %%I in ($(MDDIR)\*.md) do minipage -css "./default.css" -readme-to-index -sidebar $(MDDIR)\Sidebar.md $(MDDIR)\Header.md $(CURDIR)/caution.md "%%~I" > "$(HTMLDIR)\%%~nI.html"
cd "$(HTMLDIR)" && $(MV) "README.html" "index.html"
for /D %%I in ($(MDDIR)\*.files) do robocopy "%%~I" "$(HTMLDIR)\%%~nI.files" /E
```
（for文は CMD.EXE の形式です。bash/PowerShellではそちらの for に直してください）

- `$(HTMLDIR)` … HTML ファイル群を置くディレクトリ
- [minipage]は、markdown ファイルを HTML へ変換する簡易ページジェネレータ
- ここで記述している default.css は別途手作業で作って $(HTMLDIR) に置いています。-css は指定しなくても、minipage のデフォルトでも閲覧に支障はありませんが、元ページとそっくりにしたい場合はページ「CSS」の内容をコピーしたファイルを指定すればそこそこ再現度が高くなります。

[rclone]: https://rclone.org/
[minipage]: https://github.com/hymkor/minipage