Go製 wifky向けツール
====================

A Single File WikiEngine - wifky 向けに Go言語で作っている自分用ツール群です。  
（改善のため、随時、更新中です）

wifky コンテンツの markdown/HTML化のためのツール
------------------------------------------------

- [wifky2md](./cmd/wifky2md/README.md) wifky の文法で書かれたテキストファイルを markdown 形式にコンバートして、標準出力へ出す（**主にライブラリテスト用**）
- **[wifky2fs](./cmd/wifky2fs/README.md)** wifky のデータディレクトリ以下を markdown ファイルとリンクされた添付ファイル群のセットに一括コンバートする（**こちらが本命**）
- [indexpage](./cmd/indexpage/README.md) 目次ページを作る
- [joinarticles](./cmd/joinarticles/README.md) markdown ファイルを連結する（にっきの表紙用）
- [stamp](./cmd/stamp/README.md) ファイルの最終更新日時だけを保存・復元する

---

- [wifky コンテンツのHTML化の手順例](migration.md)