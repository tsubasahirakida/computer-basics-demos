# 第10章 プロセスのメモリの地図

コマンドはリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Apple clang 21.0.0、Go 1.27.5 で確かめたものです。番地と PID は実行のたびに変わります。

## 1. 番地と vmmap を突き合わせる

ターミナル1で実行し、Enter を押さずに待ちます。

```
mkdir -p stack-and-heap/bin
clang -O1 -o stack-and-heap/bin/layout stack-and-heap/layout.c
./stack-and-heap/bin/layout
```

ターミナル2で、表示された PID を指定します。

```
vmmap <PID>
```

`<PID>` は数字に置き換えます。2回起動すると番地が変わることも確かめます。

## 2. 深い再帰（C と Go）

C は途中で落ちます（終了コード 139）。それが正しい動きです。

```
ulimit -s
clang -O1 -o stack-and-heap/bin/deep stack-and-heap/deep.c
./stack-and-heap/bin/deep
echo $?
go run ./stack-and-heap/godeep
go build -o stack-and-heap/bin/godeep ./stack-and-heap/godeep
go tool objdump -s 'main\.dive' stack-and-heap/bin/godeep
```

## 3. エスケープ解析

```
go build -gcflags=-m -o stack-and-heap/bin/escape ./stack-and-heap/escape
```

## 4. 消さないキャッシュ

Node.js 22.24 で確かめました。10万件で止まります。

```
node stack-and-heap/cache-leak.ts
```

## 見る所

- 表示した番地が、`vmmap` のどの行の範囲に入るか
- `deep` が落ちる段数が、`8176KB ÷ 1段の大きさ` に合うこと
- `moved to heap: p` が、番地を返す関数の行に出ること
