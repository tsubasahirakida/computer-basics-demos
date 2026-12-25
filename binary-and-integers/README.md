# 第2章 2進数と整数

コマンドはリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Go 1.27.5、Node.js 22.24.0 で確かめたものです。

## 1. 基数を変える

```
printf '%x\n' 255
printf '%d\n' 0xff
echo $((2#11111011))
```

## 2. 2バイトのファイルを16進と2進で見る

```
mkdir -p binary-and-integers/bin
printf '\x05\xfb' > binary-and-integers/bin/two.bin
xxd binary-and-integers/bin/two.bin
xxd -b binary-and-integers/bin/two.bin
```

## 3. Go のプログラム

```
go run ./binary-and-integers/bits
go run ./binary-and-integers/overflow
go run ./binary-and-integers/shift
```

見る所

- `bits`：`uint8` の 251 と `int8` の -5 は、ビットが同じ
- `overflow`：127 + 1 が -128 になり、エラーは出ない
- `shift`：`11111000` を右にずらすと、符号ありと符号なしで結果が違う

## 4. JavaScript の大きな整数

```
node -e 'console.log(2**53, 2**53 + 1)'
node -e 'console.log(JSON.parse("{\"id\": 9007199254740993}").id)'
node -e 'console.log(Number.MAX_SAFE_INTEGER, Number.isSafeInteger(9007199254740993))'
node -e 'console.log(JSON.parse("{\"id\": \"9007199254740993\"}").id)'
node -e 'console.log(2n**53n + 1n)'
```
