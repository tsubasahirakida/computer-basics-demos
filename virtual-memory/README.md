# 第9章 仮想記憶とページ

コマンドはリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Apple clang 21.0.0、Go 1.27.5 で確かめたものです。

## 1. ページの大きさ

```
sysctl hw.pagesize
getconf PAGESIZE
docker run --rm ubuntu:26.04 getconf PAGESIZE
```

## 2. 256MB を確保して、触る（C）

Enter を2回押すと終わります。

```
mkdir -p virtual-memory/bin
clang -O1 -o virtual-memory/bin/touch virtual-memory/touch.c
./virtual-memory/bin/touch
```

## 3. Go の make で同じことをする

```
go run ./virtual-memory/gotouch
```

## 見る所

- `malloc` や `make` の後は VSZ だけが増え、RSS はほぼ変わらない
- 書き込んだ後に RSS が約 256MB 増える
- `minflt` の増え方が、ページ数（16384）とほぼ同じになる
