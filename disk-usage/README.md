# 第18章 ファイルのサイズとディスクの使用量

`go run` と `zsh disk-usage/clone.sh` はリポジトリのルートで実行します。出力は Apple M1、macOS 26.2（APFS）、Go 1.27.5、Docker の `ubuntu:26.04` で確かめたものです。

## 1. 切り上げ

一時ディレクトリの中で試します。終わったら `cd -` で戻ります。

```
cd "$(mktemp -d)"
diskutil info /System/Volumes/Data | grep "Block Size"
printf 'hi' > small.txt
ls -l small.txt
stat -f '%z bytes, %b blocks, %k blksize' small.txt
du -h small.txt
touch empty.txt
head -c 4096 /dev/zero > b4096.bin
head -c 4097 /dev/zero > b4097.bin
ls -ls empty.txt b4096.bin b4097.bin
du -h empty.txt b4096.bin b4097.bin
rm small.txt empty.txt b4096.bin b4097.bin
cd -
```

## 2. 小さいファイルが大量

1000 個を一時ディレクトリに作り、終わると消します。

```
go run ./disk-usage/manysmall
```

## 3. 穴あきファイル

```
cd "$(mktemp -d)"
mkfile -n 100m sparse.bin
ls -ls sparse.bin
du -h sparse.bin
du -A -h sparse.bin
cat sparse.bin > filled.bin
du -h filled.bin
cp sparse.bin sparse-cp.bin
du -h sparse-cp.bin
rm sparse.bin filled.bin sparse-cp.bin
cd -
```

Linux の場合は次のとおりです。最後の `cp --reflink=always` は失敗します。

```
docker run --rm ubuntu:26.04 bash -c 'cd /tmp; truncate -s 100M s.bin; ls -l s.bin; du -h s.bin; du -h --apparent-size s.bin; printf a > one; ls -l one; du -h one; dd if=/dev/urandom of=b bs=1M count=10 status=none; cp --reflink=always b c; echo exit=$?'
```

## 4. クローン

一時ディレクトリに最大で 700MiB ほど作り、終わると消します。空きに余裕がある状態で実行します。30秒ほどかかります。

```
zsh disk-usage/clone.sh
```

## 5. df と単位

```
df -k / /System/Volumes/Data | awk 'NR>1 {print $4}' | uniq | wc -l
cd "$(mktemp -d)"
mkfile 100m zero100.bin
du -h zero100.bin
du --si zero100.bin
rm zero100.bin
cd -
lsof +L1 | sort -k7 -n -r | head
```

## 見る所

- 大きさ（`ls -l`）と割り当て（`du`）は別の数字
- `stat` や `ls -s` のブロック数は 512 バイト単位
- `cp -c` は `df` の空きを減らさないが、`du` の合計には共有分も入る
- `df` の値はほかの書き込みでも動くので、何回か測る
