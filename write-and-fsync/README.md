# 第19章 書き込みはいつディスクに届くか

コマンドはリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Apple clang 21.0.0、Go 1.27.5、Docker の `ubuntu:26.04` で確かめたものです。時間は回と環境で変わります。

ファイルはすべて一時ディレクトリに作り、プログラムか下の手順で消します。

## 1. write、fsync、F_FULLFSYNC の時間（macOS）

```
mkdir -p write-and-fsync/bin
clang -O1 -o write-and-fsync/bin/sync write-and-fsync/sync.c
./write-and-fsync/bin/sync
go run ./write-and-fsync/gosync
```

## 2. 突然終わると、どこまで残るか

```
d=$(mktemp -d)
go run ./write-and-fsync/lostbuf buffered "$d/buffered.log"
go run ./write-and-fsync/lostbuf flush "$d/flush.log"
go run ./write-and-fsync/lostbuf direct "$d/direct.log"
wc -lc "$d/buffered.log" "$d/flush.log" "$d/direct.log"
tail -n 2 "$d/buffered.log"
rm "$d/buffered.log" "$d/flush.log" "$d/direct.log"
rmdir "$d"
```

プログラムは自分に `SIGKILL` を送って終わるので、`signal: killed` と出ます。

## 3. printf と write の順番

```
clang -O1 -o write-and-fsync/bin/stdio write-and-fsync/stdio.c
./write-and-fsync/bin/stdio
./write-and-fsync/bin/stdio | cat
```

## 4. ページキャッシュ（Linux のコンテナ）

```
docker run --rm -it ubuntu:26.04 bash
```

コンテナの中で実行します。

```
grep '^Cached:' /proc/meminfo
head -c 200M /dev/zero > /tmp/big
grep '^Cached:' /proc/meminfo
sync
gnudd if=/tmp/big iflag=nocache count=0 status=none
grep '^Cached:' /proc/meminfo
time gnucat /tmp/big > /dev/null
grep '^Cached:' /proc/meminfo
time gnucat /tmp/big > /dev/null
rm /tmp/big
```

見終わったら `exit` でコンテナを抜けます。

## 5. 別名で書いて rename

```
go run ./write-and-fsync/atomic overwrite
go run ./write-and-fsync/atomic replace
```

## 見る所

- `F_FULLFSYNC` は `fsync` よりずっと長くかかる。Go の `f.Sync()` は macOS では `F_FULLFSYNC`
- `buffered` のログだけが途中で切れる
- パイプに通すと `printf` と `write` の順番が変わる
- `Cached` がファイルの大きさぶん増減する
- `overwrite` では長さの違う読み込みがあり、`replace` では 0 回
