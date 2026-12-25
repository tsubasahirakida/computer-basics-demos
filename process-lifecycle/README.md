# 第13章 プロセスの一生

コマンドはリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Apple clang 21.0.0、Go 1.27.5 で確かめたものです。PID と番地は実行のたびに変わります。どのプログラムも自分で終わります（`zombie` は 30 秒後、`signal` はシグナルが届かなければ 60 秒後）。

## 1. ビルドする

```
mkdir -p process-lifecycle/bin
clang -O1 -o process-lifecycle/bin/fork process-lifecycle/fork.c
clang -O1 -o process-lifecycle/bin/cow process-lifecycle/cow.c
clang -O1 -o process-lifecycle/bin/exec process-lifecycle/exec.c
clang -O1 -o process-lifecycle/bin/zombie process-lifecycle/zombie.c
clang -O1 -o process-lifecycle/bin/orphan process-lifecycle/orphan.c
go build -o process-lifecycle/bin/signal ./process-lifecycle/signal
```

## 2. fork、コピーオンライト、exec

```
./process-lifecycle/bin/fork
./process-lifecycle/bin/cow
./process-lifecycle/bin/exec ls process-lifecycle/exec.c
./process-lifecycle/bin/exec sh -c 'exit 3'
./process-lifecycle/bin/exec no-such-command
```

## 3. ゾンビと孤児

`zombie` を背景で動かしたら、30 秒以内に `ps` を打ちます。`orphan` のあとの `ps` は、「2秒後」の行が出てから打ちます。

```
./process-lifecycle/bin/zombie &
ps -o pid,ppid,stat,command -t $TTY
./process-lifecycle/bin/orphan
ps -o pid,ppid,command -p 1
```

## 4. 状態

`sleep 100` は Ctrl+Z で止め、`ps` を見てから `fg` で再開し、Ctrl+C で終わらせます。`yes` は必ず `kill %1` で止めます。

```
sleep 100
ps -o pid,ppid,stat,command -t $TTY
fg
yes > /dev/null &
ps -o pid,stat,%cpu,command -t $TTY
kill %1
```

## 5. シグナル

`kill` と `kill -9` は、どちらも `PID:` の行が出てから打ちます。

```
./process-lifecycle/bin/signal &
kill $!
wait $!
echo $?
./process-lifecycle/bin/signal &
kill -9 $!
wait $!
echo $?
```

## 見る所

- `fork` の後の行が 2 回出る。戻り値は親が子の PID、子が 0
- `cow` は番地が同じでも、親の値が変わらない
- ゾンビは STAT が `Z`、名前が `<defunct>`
- `kill` では後始末のメッセージが出て `0`、`kill -9` では出ずに `137`
