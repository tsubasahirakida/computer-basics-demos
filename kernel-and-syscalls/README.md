# 第12章 カーネルとシステムコール

コマンドはリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Go 1.27.5、Docker の `ubuntu:26.04` で確かめたものです。時間は回と環境で変わります。

## 1. 書き方ごとの時間（macOS）

```
go build -o kernel-and-syscalls/bin/writes ./kernel-and-syscalls/writes
./kernel-and-syscalls/bin/writes one
./kernel-and-syscalls/bin/writes bufio
./kernel-and-syscalls/bin/writes all
```

## 2. strace で cat を見る（Linux のコンテナ）

```
docker run --rm -it ubuntu:26.04 bash
```

コンテナの中で実行します。`ubuntu:26.04` の `cat` は `splice` を使うので、GNU 版の `gnucat` を使います。

```
apt-get update
apt-get install -y strace
printf 'hello\n' > /tmp/hello.txt
strace gnucat /tmp/hello.txt
apt-get install -y nodejs
strace -f -e trace=write node -e 'console.log("hello")' | cat
```

`| cat` を外すと、Node.js が端末を開き直すので、書き込み先の番号が 1 以外になります。見終わったら `exit` でコンテナを抜けます。

## 3. write の回数を数える

```
GOOS=linux GOARCH=arm64 go build -o kernel-and-syscalls/bin/writes-linux ./kernel-and-syscalls/writes
docker run --rm -it -v "$PWD/kernel-and-syscalls/bin:/demo:ro" ubuntu:26.04 bash
```

コンテナの中で実行します。`one` は `strace` を付けると 1 分以上かかります。

```
apt-get update
apt-get install -y strace
strace -f -c -e trace=write /demo/writes-linux one
strace -f -c -e trace=write /demo/writes-linux bufio
strace -f -c -e trace=write /demo/writes-linux all
```

## 4. svc 命令と libSystem

```
go tool objdump -s 'linux\.Syscall6' kernel-and-syscalls/bin/writes-linux
nm -u kernel-and-syscalls/bin/writes
```

## 5. カーネルと待ちの場所

```
uname -v
uname -r
docker run --rm ubuntu:26.04 uname -r
sleep 30 &
sample $! 1
```

## 見る所

- `strace` の `openat`、`read`、`write`、`close`
- `write` の回数は `one` が 100 万回台、`bufio` が 246 回、`all` が 2 回
- コンテナの `uname -r` は、VM のカーネルの版
