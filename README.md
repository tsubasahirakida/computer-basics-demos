# computer-basics-demos

Zenn の本「コンピュータの基礎を『手元の Mac で動かして』学ぶ」のデモです。

章ごとにフォルダが分かれています。実行の順番と見る所は、各フォルダの `README.md` に書いてあります。

## 用意するもの

- macOS（Apple Silicon）。出力は Apple M1、macOS 26.2 で確かめたものです
- Command Line Tools（`xcode-select --install`）
- Go 1.27
- Docker（Linux の中を見る章だけ）
- Rosetta（第6章で Intel 向けのバイナリを動かす所だけ）
- Node.js 22.18 以降（任意。`.ts` のデモを動かす所だけ）

## 実行のしかた

リポジトリのルートで実行します。Go のプログラムは次の形です。

```
go run ./<章のフォルダ>/<プログラム名>
```

C のプログラムは、各章の `README.md` にあるコマンドでビルドします。ビルドしたものは各章の `bin/` に出ます。
