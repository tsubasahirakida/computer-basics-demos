# 第14章 ファイルディスクリプタとパイプ

コマンドはリポジトリのルートで、zsh で実行します。出力は Apple M1、macOS 26.2、Apple clang 21.0.0、Go 1.27.5 で確かめたものです。PID、端末の番号、`ls` の行数は環境で変わります。どのプログラムも自分で終わります。

## 1. ビルドする

```
mkdir -p file-descriptors/bin
clang -O1 -o file-descriptors/bin/redirect file-descriptors/redirect.c
clang -O1 -o file-descriptors/bin/pipe file-descriptors/pipe.c
clang -O1 -o file-descriptors/bin/pipebuf file-descriptors/pipebuf.c
go build -o file-descriptors/bin/listen ./file-descriptors/listen
go build -o file-descriptors/bin/leak ./file-descriptors/leak
```

## 2. 番号の割り当てと、付け替え

```
go run ./file-descriptors/fds
./file-descriptors/bin/redirect file-descriptors/bin/out.txt echo hello
cat file-descriptors/bin/out.txt
```

`sleep` を背景で動かしてから、1秒ほど待って `lsof` を打ちます。

```
sleep 30 > file-descriptors/bin/out.txt 2>&1 &
lsof -a -d 0-2 -p $!
kill $!
sleep 30 | sleep 30 &
lsof -a -d 0-2 -p $(pgrep -d , -P $$ sleep)
kill %%
```

## 3. パイプ

`pipe leak` は、`wc（PID ...）の終わりを 10 秒待つ` の行が出てから、10秒以内に `lsof` を打ちます。10秒を過ぎると親がパイプを閉じて終わります。

```
./file-descriptors/bin/pipe
./file-descriptors/bin/pipe leak &
P=$!
lsof -a -d 0-4 -p $P,$(pgrep -d , -P $P)
./file-descriptors/bin/pipebuf
```

`yes` は、`sleep 3` が終わると自分で終わります。`ps` は3秒以内に打ちます。

```
yes | sleep 3 &
ps -o pid,stat,%cpu,command -t $TTY
yes | head -1
echo $pipestatus
```

## 4. 2>&1 の順番

```
ls go.mod no-such > file-descriptors/bin/out.txt 2>&1
cat file-descriptors/bin/out.txt
ls go.mod no-such 2>&1 > file-descriptors/bin/out.txt
cat file-descriptors/bin/out.txt
```

## 5. ソケットと fd の上限

`listen` は30秒で終わります。`PID:` の行が出てから `lsof` を打ちます。

```
./file-descriptors/bin/listen &
lsof -p $!
kill $!
```

上限を下げる操作は、`( )` で囲んだサブシェルの中だけで行います。

```
(ulimit -n 64; ./file-descriptors/bin/leak)
(ulimit -HSn 64; ./file-descriptors/bin/leak)
```

## 見る所

- 閉じた番号（3）が、次に開いたファイルに使われる
- `pipe leak` では、親が書く側の fd を持っている間、`wc` が終わらない
- `yes | sleep 3` の `yes` は、CPU を使わずに待っている
- Go のプログラムは、ソフトリミットだけを下げても自分で引き上げる
