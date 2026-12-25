# 第20章 デバイスと入出力

コマンドはリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Go 1.27.5、Docker の `ubuntu:26.04` で確かめたものです。値は回と環境で変わります。

`/dev/disk*` は `ls` と `stat` で見るだけにし、読み書きしません。

## 1. デバイスファイル

```
ls -l /dev/null /dev/zero /dev/random /dev/tty /dev/disk0 /dev/rdisk0
stat -f '%N  %HT  major=%Hr minor=%Lr' /dev/null /dev/zero /dev/random /dev/tty /dev/disk0 /dev/rdisk0
echo hi > /dev/null
head -c 8 /dev/random | xxd
head -c 8 /dev/zero | xxd
go run ./devices-and-io/devread /dev/random /dev/zero go.mod
```

## 2. 端末

ターミナル A で `tty` を実行し、出た名前に、ターミナル B から書き込みます（番号は自分の値に置き換えます。自分で開いた端末に限ります）。

```
tty
echo hello > /dev/ttys004
```

`cat` を引数なしで実行すると、Enter を押すまで出力されません。Ctrl+D で終わります。

## 3. iostat

500MB のファイルを一時ディレクトリに作って消します。

```
d=$(mktemp -d)
iostat -d -w 1 -c 12 disk0 &
sleep 4; dd if=/dev/zero of="$d/big" bs=1m count=500
wait
rm "$d/big"
rmdir "$d"
```

## 4. ドライバの積み重なり

```
ioreg -c IOEmbeddedNVMeBlockDevice -r -t -d 1 -w 0 | grep -o '<class [A-Za-z0-9_]*'
ioreg -c IOEmbeddedNVMeBlockDevice -r -d 4 -w 0 | grep -o '<class [A-Za-z0-9_]*'
```

`ioreg` の出力を丸ごと人に見せないでください。個体の情報が含まれます。

## 5. 割込みの回数（Linux のコンテナ）

```
docker run --rm -it ubuntu:26.04 bash
```

コンテナの中で実行します。`readlink` の末尾がディスクの機器の名前です。

```
readlink -f /sys/block/vda/device
grep -E 'CPU0|arch_timer|virtio2' /proc/interrupts
sleep 5
grep -E 'CPU0|arch_timer|virtio2' /proc/interrupts
dd if=/dev/zero of=/tmp/x bs=1M count=100 conv=fsync status=none
grep -E 'CPU0|arch_timer|virtio2' /proc/interrupts
rm /tmp/x
```

見終わったら `exit` でコンテナを抜けます。

## 見る所

- `/dev` の行の先頭が `b` か `c` か、デバイス番号
- `dd` の前後で `iostat` の `MB/s` と `KB/t` が跳ねる
- 100MB 書いても、ディスクの割込みは数十回しか増えない
