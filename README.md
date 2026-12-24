Go製 wifky向けツール
====================

A Single File WikiEngine - wifky 向けに Go言語で作っている自分用ツール群です。  
（改善のため、随時、更新中です）

wifky2md
--------

wifky の文法で書かれたテキストファイルを markdown 形式にコンバートして、標準出力へ出すだけ

- ソースは UTF-8 であるものとする。
- 単機能すぎるので、基本的に使わない。**ほぼライブラリテスト用**

インストール：  
　``go install github.com/hymkor/go-wifky/cmd/wifky2md@latest``

実行：  
　``wifky2md wifky-source.txt > markdown.md``

オプション:  
  `-O` 標準出力に出さず、ソースの拡張子を .md にしたファイルとして生成する。
       `wifky2md -O *.txt` といった使い方を想定  
  `-D` デバッグ出力

wifky2fs
--------

wifky のデータディレクトリ以下を markdown ファイルとリンクされた添付ファイル群のセットに一括コンバートする。

- **こちらが本命**。
- EUC-JP を UTF-8 へ変換する機能あり
  - 出力は UTF-8 , 改行は LF 固定（入力は CRLF でもよい）
- データディレクトリは事前に FTP, rclone などで、ローカルへコピー済であるものとする
  - なるべくタイムスタンプを維持するツールの利用を推奨する
- 出力データは次のような構成となる
  - `(出力先ディレクトリ)/(ページ名).md` … markdown ファイル
  - `(出力先ディレクトリ)/(ページ名).files/(添付ファイル名)`
  - `(出力先ディレクトリ)/(ページ名).txt` … 元ソースデータのファイル名・文字コード・改行コードだけを変換したテキスト。文法は wifky のまま。処理過程で作成される中間生成物
  - ファイルシステム的に使えない文字は次のとおりに倍角文字に置換する
    - `<` → &#xFF1C;
    - `>` → &#xFF1E;
    - `:` → &#xFF1A;
    - `"` → &#x201D;
    - `/` → &#xFF0F;
    - `\` → &#xFFE5;
    - `|` → &#xFF5C;
    - `?` → &#xFF1F;
    - `*` → &#xFF0A;
    - "\x00" -> &#x2400;（NUL文字+タグ名をファイル名とした添付ファイルでタグが表現されているため）

インストール：  
　``go install github.com/hymkor/go-wifky/cmd/wifky2fs@latest``

実行：  
　``wifky2fs {オプション} 〈データディレクトリ〉 〈出力先ディレクトリパス〉``

オプション：  
　`-eucjp`：ファイル名・ソースの文字コードとして EUC-JP が使われている  
　`-v`：標準エラー出力に動作過程を表示する  
　`-utc` : 時刻表現に UTC を使う  
　`-frontpage-to-readme` : FrontPage を README とする  
　`-menubar`：`((menubar))` , `((adminmenu))` に置換する文言を指定する

indexpage
---------

目次ページを作る

インストール：  
　``go install github.com/hymkor/go-wifky/cmd/indexpage@latest``

実行：  
　``indexpage {オプション…} (wifky2fsの出力先ディレクトリ) > (作品ページ名).md``

オプション：  
　`-r`： 更新時間降順でソートする（指定しない時はファイル名の昇順）  
　`-utc`： 時刻表現に UTC を使う

joinarticles
------------

markdown ファイルを連結します。ただし、引数で指定したファイル全てではなく、指定したファイル名のうち、最後から5件までを採用します。
これは主に「にっきプラグイン」の表紙ページを再現するために使います。

インストール：  
　``go install github.com/hymkor/go-wifky/cmd/joinarticles@latest``

実行：
　`-n` 記事数(デフォルト5)

使用例：  
　`joinarticles (2*.md FrontPage.md > README.md`

stamp
-----

wifky はデータファイルの更新日時を、即ページの更新日時としているが、git で作業していると、ファイルの更新日時は簡単に変わってしまう。本ツールはファイルの更新日時を保存・復元する。


インストール：  
　``go install github.com/hymkor/go-wifky/cmd/stamp@latest``


タイムスタンプの保存：  
　``stamp (ディレクトリ名)… > (保存先テキストファイル)``

タイムスタンプの復元：  
　``stamp < (保存先テキストファイル)``

- 要はパラメータが：
  - １つ以上なら保存：指定された各ディレクトリ内のファイル名と更新日時の一覧を標準出力へ出力する
  - ０個なら復元：標準入力からファイル名と更新日時の一覧を読み込み、それを各ファイルへ反映する


利用例
------

(1) wifky のデータディレクトリをダウンロードする

```
mkdir index.dat
rclone copy sakura:./www/index.dat ./index.dat
```

- `sakura` は事前に rclone config で設定した接続先名。
- 別に rclone でなくとも、タイムスタンプを維持できるツールなら大丈夫
- FTP の場合は、バイナリ転送すること

(2) タイムスタンプをセーブ（任意）

```
stamp ./index.dat > timestamp.txt
```

- 別に再ダウンロードしても構わない
- 戻す時は ``stamp < timestamp.txt`` (カレントディレクトリはセーブ時と一致させておくこと）

(3) wifky のデータディレクトリ → GitHub 向け markdownファイル等一式

```
wifky2fs -menubar "[FrontPage](README.md) [Index](IndexPage.md) [Recent](RecentPage.md)" -utc -eucjp $(DATDIR) $(MDDIR)
joinarticles $(MDDIR)/(2*.md $(MDDIR)/FrontPage.md > $(MDDIR)/README.md
indexpage -utc $(MDDIR) > $(MDDIR)/IndexPage.md
indexpage -utc -r $(MDDIR) > $(MDDIR)/RecentPage.md
```

- `$(DATDIR)` … wifky のデータディレクトリ(wifky.dat)をダウンロードした場所
- `$(MDDIR)` … GitHub 向け markdownファイル置き場

(4) markdownファイル等一式 → HTMLファイル群一式 

```
for %%I in ($(MDDIR)\*.md) do minipage -css "./default.css" -readme-to-index -sidebar $(MDDIR)\Sidebar.md $(MDDIR)\Header.md $(CURDIR)/caution.md "%%~I" > "$(HTMLDIR)\%%~nI.html"
cd "$(HTMLDIR)" && $(MV) "README.html" "index.html"
for /D %%I in ($(MDDIR)\*.files) do robocopy "%%~I" "$(HTMLDIR)\%%~nI.files" /E
```

- `$(HTMLDIR)` … HTML ファイル群を置くディレクトリ
- [minipage]は、markdown ファイルを HTML へ変換する簡易ページジェネレータ
- ここで記述している default.css は別途手作業で作って $(HTMLDIR) に置いています。-css は指定しなくても、minipage のデフォルトでも閲覧に支障はありませんが、元ページとそっくりにしたい場合はページ「CSS」の内容をコピーしたファイルを指定すればそこそこ再現度が高くなります。

[rclone]: https://rclone.org/
[minipage]: https://github.com/hymkor/minipage
