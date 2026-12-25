# 第6章 ソースが実行ファイルになるまで

コマンドはリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Apple clang 21.0.0、Go 1.27.5 で確かめたものです。

## 1. 別々にコンパイルして、つなぐ

```
mkdir -p executable-and-linking/bin
clang -O1 -c -o executable-and-linking/bin/add.o executable-and-linking/add.c
clang -O1 -c -o executable-and-linking/bin/main.o executable-and-linking/main.c
nm executable-and-linking/bin/add.o executable-and-linking/bin/main.o
objdump -d -r executable-and-linking/bin/main.o
clang -o executable-and-linking/bin/addmain executable-and-linking/bin/main.o executable-and-linking/bin/add.o
nm executable-and-linking/bin/addmain
objdump -d executable-and-linking/bin/addmain
./executable-and-linking/bin/addmain
```

## 2. 実行ファイルの中身とライブラリ

```
file executable-and-linking/bin/add.o executable-and-linking/bin/addmain /bin/ls
xxd -l 16 executable-and-linking/bin/addmain
otool -L executable-and-linking/bin/addmain
```

## 3. CPU と OS を変えてビルドする

```
go build -o executable-and-linking/bin/target ./executable-and-linking/target
GOOS=linux GOARCH=amd64 go build -o executable-and-linking/bin/target-linux-amd64 ./executable-and-linking/target
GOOS=linux GOARCH=arm64 go build -o executable-and-linking/bin/target-linux-arm64 ./executable-and-linking/target
file executable-and-linking/bin/target*
./executable-and-linking/bin/target
./executable-and-linking/bin/target-linux-arm64
```

最後のコマンドは `exec format error` で失敗します（それが正しい動きです）。

## 4. Linux のコンテナで動かす（Docker が必要）

```
docker run --rm -v "$PWD/executable-and-linking/bin:/w:ro" ubuntu:26.04 /w/target-linux-arm64
docker run --rm -v "$PWD/executable-and-linking/bin:/w:ro" ubuntu:26.04 /w/target-linux-amd64
docker run --rm -v "$PWD/executable-and-linking/bin:/w:ro" ubuntu:26.04 /w/addmain
```

3つめは、macOS 向けの実行ファイルなので失敗します。

## 5. platform の警告を出す

amd64 向けのイメージを作り、指定なしで実行します。終わったらイメージを消します。

```
docker build --platform linux/amd64 -t exe-demo:amd64 -f executable-and-linking/Dockerfile executable-and-linking/bin
docker run --rm exe-demo:amd64
docker rmi exe-demo:amd64
```

## 6. ユニバーサルバイナリと Rosetta

`arch -x86_64` には Rosetta が要ります。

```
file /bin/ls
uname -m
arch -x86_64 uname -m
```

## 見る所

- `add.o` の `_add` は `T`、`main.o` の `_add` は `U`。リンク後は `T` になる
- `main.o` の `bl` は行き先が決まっていない。リンク後は `_add` の番地になる
- `_printf` はリンク後も `U`。実行するときに libSystem とつながる
- macOS 向けの Go の実行ファイルは libSystem を使う。Linux 向けは `statically linked`
