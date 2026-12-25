# 第11章 メモリが足りなくなると

コマンドはリポジトリのルートで実行します。Mac の出力は Apple M1、macOS 26.2、Go 1.27.5 で、コンテナの出力は Docker 24.0.2 の `ubuntu:26.04` で確かめたものです。

## 1. Mac のメモリの状態を読む

読むだけのコマンドです。メモリに負荷はかけません。

```
vm_stat
memory_pressure -Q
sysctl vm.swapusage
```

## 2. ページ置換え（FIFO と LRU）

```
go run ./memory-pressure/replace
```

同じ並びを、アプリの LRU キャッシュでも確かめます（Node.js 22.24）。

```
node memory-pressure/lru-cache.ts
```

## 3. コンテナの上限を超える

Linux 向けにビルドします。Intel の Mac では `GOARCH=amd64` にします。

```
GOOS=linux GOARCH=arm64 go build -o memory-pressure/bin/hog ./memory-pressure/hog
```

`Killed` と終了コード 137 になるのが正しい動きです。

```
docker run --rm --memory=64m --memory-swap=64m -v "$PWD/memory-pressure/bin:/demo:ro" ubuntu:26.04 sh -c '/demo/hog -mb 200; echo "exit: $?"; cat /sys/fs/cgroup/memory.events'
docker run --rm --memory=64m -v "$PWD/memory-pressure/bin:/demo:ro" ubuntu:26.04 sh -c '/demo/hog -mb 200; echo "exit: $?"'
docker run --rm --memory=64m --memory-swap=64m -v "$PWD/memory-pressure/bin:/demo:ro" ubuntu:26.04 sh -c '/demo/hog -mb 200 -touch=false; echo "exit: $?"; cat /sys/fs/cgroup/memory.events'
```

`hog` は、512MB より大きい指定を受け付けません。コンテナの外（Mac）で直接動かす必要はありません。

## 見る所

- スワップなしは 60MB、スワップありは 120MB と表示した後に `Killed`（環境にスワップがないと、どちらも 60MB 前後）
- `-touch=false` は、上限より多く確保しても完走する
- `memory.events` の `oom_kill`
