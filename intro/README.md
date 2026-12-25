# 第1章 自分の Mac の中身を見る

コマンドはリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Go 1.27.5 で確かめたものです。

## 1. 部品を見る

```
sysctl machdep.cpu.brand_string hw.ncpu hw.perflevel0.physicalcpu hw.perflevel1.physicalcpu hw.memsize hw.pagesize hw.cachelinesize
```

## 2. プログラムを動かす（ターミナル1）

```
go build -o intro/bin/hello ./intro/hello
./intro/bin/hello
```

`PID:` が表示され、Enter を押すまで待ちます。そのままにしておきます。

## 3. 外から調べる（ターミナル2）

```
PID=$(pgrep -n -x hello)
xxd intro/bin/hello.txt
file intro/bin/hello
go tool objdump -s 'main\.main' intro/bin/hello
ps -o pid,rss,vsz -p $PID
ps -o pid,ppid,stat,command -p $PID
lsof -p $PID
ls -li intro/bin/hello.txt
stat -f 'inode=%i size=%z blocks=%b mode=%Sp links=%l' intro/bin/hello.txt
```

## 見る所

- `hello.txt` の `あ` が3バイトになっている
- `objdump` で、ソースの1行が何個もの命令になっている
- VSZ は数百GB、RSS は数MB
- `lsof` の FD 欄に `0u`、`1u`、`2u` がある
- 8バイトのファイルの `blocks` が 8（512バイト × 8）

調べ終わったら、ターミナル1で Enter を押して終了します。
