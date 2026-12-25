# 第15章 スレッドとスケジューリング

コマンドはリポジトリのルートで、zsh で実行します。出力は Apple M1、macOS 26.2、Apple clang 21.0.0、Go 1.27.5、Docker 24.0.2（`ubuntu:26.04`）で確かめたものです。時間と回数は実行のたびに変わります。どのプログラムも自分で終わります。

## 1. ビルドする

```
mkdir -p threads-and-scheduling/bin
clang -O1 -o threads-and-scheduling/bin/shared threads-and-scheduling/shared.c
clang -O1 -o threads-and-scheduling/bin/waiters threads-and-scheduling/waiters.c
go build -o threads-and-scheduling/bin/threads ./threads-and-scheduling/threads
GOOS=linux GOARCH=arm64 go build -o threads-and-scheduling/bin/burn ./threads-and-scheduling/burn
```

## 2. スレッドを見る

`threads` は20秒で終わります。`PID:` の行が出てから、数秒待って `ps` を打ちます。

```
./threads-and-scheduling/bin/shared
./threads-and-scheduling/bin/threads 2 &
ps -M -p $!
kill $!
```

## 3. 待つ仕事と計算する仕事

```
./threads-and-scheduling/bin/waiters wait 8
./threads-and-scheduling/bin/waiters wait 64
./threads-and-scheduling/bin/waiters wait 512
./threads-and-scheduling/bin/waiters cpu 8
./threads-and-scheduling/bin/waiters cpu 64
./threads-and-scheduling/bin/waiters cpu 512
```

## 4. コンテキストスイッチの回数（Docker）

```
docker run --rm -it --cpuset-cpus=0 -v "$PWD/threads-and-scheduling/ctxt.sh:/ctxt.sh:ro" ubuntu:26.04 sh /ctxt.sh
```

## 5. CPU の上限（Docker）

```
docker run --rm -it -v "$PWD/threads-and-scheduling/bin:/demo:ro" ubuntu:26.04 /demo/burn
docker run --rm -it --cpus=0.5 -v "$PWD/threads-and-scheduling/bin:/demo:ro" ubuntu:26.04 /demo/burn
docker run --rm -it --cpus=0.5 ubuntu:26.04 sh -c 'nproc; cat /sys/fs/cgroup/cpu.max'
```

## 見る所

- `shared` では、`value` の番地は同じで、`local` の番地はスレッドごとに違う
- `wait` は本数を増やしても時間がほぼ同じ。`cpu` は本数にほぼ比例して延びる
- 計算し続けるシェルは `nonvoluntary`、待つシェルは `voluntary` が多い
- `--cpus=0.5` では、合計が約2倍になり、ときどき1回が数十ミリ秒かかる
