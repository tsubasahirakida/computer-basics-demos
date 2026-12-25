# 第5章 CPU と命令

コマンドはリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Apple clang 21.0.0、Go 1.27.5 で確かめたものです。コンパイラの版が違うと、命令の並びや番地は変わることがあります。

## 1. CPU を確かめる

```
sysctl -n machdep.cpu.brand_string
uname -m
```

## 2. C の関数をアセンブリにする

```
mkdir -p cpu-and-instructions/bin
clang -S -O1 -o cpu-and-instructions/bin/add.s cpu-and-instructions/add.c
cat cpu-and-instructions/bin/add.s
clang -S -O0 -o cpu-and-instructions/bin/add-O0.s cpu-and-instructions/add.c
cat cpu-and-instructions/bin/add-O0.s
clang -O1 -c -o cpu-and-instructions/bin/add.o cpu-and-instructions/add.c
objdump -d cpu-and-instructions/bin/add.o
```

## 3. Go の同じ関数を見る

```
go build -o cpu-and-instructions/bin/goadd ./cpu-and-instructions/goadd
go tool objdump -gnu -s 'main\.(add|sum)' cpu-and-instructions/bin/goadd
```

## 4. panic の位置を命令に結びつける

2つめのコマンドは panic で終了します（それが正しい動きです）。

```
go build -o cpu-and-instructions/bin/nilpanic ./cpu-and-instructions/nilpanic
./cpu-and-instructions/bin/nilpanic
go tool objdump -s 'main\.main' cpu-and-instructions/bin/nilpanic
```

## 見る所

- `-O1` の `add` は `add` と `ret` の2命令、`-O0` は8命令
- `objdump` の番地が4ずつ増える（ARM64 の命令は4バイト）
- `sum` のループは `ldr`、`add`、`subs`、`b.ne` の4命令。Go は5命令
- panic の `+0x20` を `main.main` の先頭の番地に足すと、0番地を読む `LDP` に当たる
