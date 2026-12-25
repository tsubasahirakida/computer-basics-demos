# 第17章 ファイルの実体は inode

`go run` と `docker` はリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Go 1.27.5、Docker の `ubuntu:26.04` で確かめたものです。PID と inode 番号は実行のたびに変わります。

## 1. ハードリンク、mv、シンボリックリンク

一時ディレクトリの中で試します。終わったら `cd -` でリポジトリのルートに戻ります。

```
cd "$(mktemp -d)"
echo "hello" > one.txt
ln one.txt two.txt
ls -li
stat -x one.txt
echo "world" >> two.txt
cat one.txt
rm one.txt
ls -li
cat two.txt
ls -i two.txt
mkdir sub
mv two.txt sub/moved.txt
ls -i sub/moved.txt
ls -lai sub
ln sub sub2
echo "v1" > target.txt
ln -s target.txt link.txt
ls -li target.txt link.txt
readlink link.txt
cat link.txt
rm target.txt
ls -l link.txt
cat link.txt
echo "v2" > target.txt
cat link.txt
ls -ld /etc /tmp /var
```

## 2. 権限

```
printf '#!/bin/sh\necho hi\n' > hello.sh
ls -l hello.sh
./hello.sh
chmod +x hello.sh
ls -l hello.sh
./hello.sh
chmod 600 hello.sh
stat -f '%Lp %Sp %N' hello.sh
mkdir d
echo x > d/f
chmod 600 d
ls d
cat d/f
chmod 300 d
ls d
cat d/f
chmod 700 d
cd -
```

## 3. 開いたまま消す

ターミナル1で実行します。

```
go run ./filesystem-inode/holdopen
```

`Enter で続けます` が出てから、ターミナル2で打ちます。

```
PID=$(pgrep -n -x holdopen)
lsof -p $PID | grep app.log
FILE=$(lsof -p $PID | awk '/app.log/{print $NF}')
ls -li "$FILE"
du -h "$FILE"
rm "$FILE"
ls -l "$FILE"
lsof -a -p $PID +L1
```

そのあと、ターミナル1で Enter を押します。

Linux のコンテナで `(deleted)` を見るには次のとおりです（10秒ほどで終わります）。

```
env GOOS=linux GOARCH=arm64 go build -o filesystem-inode/bin/holdopen ./filesystem-inode/holdopen
docker run --rm -v "$PWD/filesystem-inode:/demo:ro" ubuntu:26.04 bash /demo/linux.sh
```

## 4. 空きが戻るのはいつか

300MiB のファイルを一時ディレクトリに作り、終わると消します。空きがそれ以上ある状態で実行します。

```
go run ./filesystem-inode/reclaim
```

Linux のコンテナで測る場合は次のとおりです。

```
env GOOS=linux GOARCH=arm64 go build -o filesystem-inode/bin/reclaim ./filesystem-inode/reclaim
docker run --rm -v "$PWD/filesystem-inode:/demo:ro" ubuntu:26.04 /demo/bin/reclaim
```

## 5. ログを空にする

`wait` は3秒ほど待ちます。終わったら `cd -` で戻ります。

```
cd "$(mktemp -d)"
( head -c 20000000 /dev/urandom; sleep 3; echo after ) > app.log &
sleep 1
ls -l app.log
: > app.log
ls -l app.log
wait
ls -l app.log
du -h app.log
( head -c 20000000 /dev/urandom; sleep 3; echo after ) >> add.log &
sleep 1
: > add.log
wait
ls -l add.log
du -h add.log
rm app.log add.log
cd -
```

## 見る所

- ハードリンクは inode 番号が同じで、片方を消しても中身が残る
- シンボリックリンクは inode が別で、行き先を消すと切れる
- `rm` しても、開いているプロセスがあるあいだは空きが戻らない
- `: > ファイル` は、書く側が追記モードでないと元の位置から書き続ける
