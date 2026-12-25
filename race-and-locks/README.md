# 第16章 競合と排他制御

コマンドはリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Go 1.27.5 で確かめたものです。数え落としの結果と時間は実行のたびに変わります。どのプログラムも自分で終わります。

## 1. 数え落とし

```
mkdir -p race-and-locks/bin
go build -o race-and-locks/bin/lost ./race-and-locks/lost
./race-and-locks/bin/lost
./race-and-locks/bin/lost
./race-and-locks/bin/lost
go tool objdump -gnu -s 'main\.inc$' race-and-locks/bin/lost
go run -race ./race-and-locks/lost
```

## 2. 直し方を比べる

```
go run ./race-and-locks/fixed
go build -o race-and-locks/bin/fixed ./race-and-locks/fixed
go tool objdump -gnu -s 'main\.withAtomic\.func1' race-and-locks/bin/fixed
go run ./race-and-locks/semaphore
```

## 3. デッドロック

`server` は3.5秒で打ち切ります。

```
go run ./race-and-locks/deadlock
go run ./race-and-locks/deadlock server
go run ./race-and-locks/deadlock ordered
```

## 4. map への並行書き込み

```
go run ./race-and-locks/mapwrite
```

## 5. JavaScript の await をまたぐ場合

```
node -e 'let n=0; async function inc(){const v=n; await null; n=v+1} Promise.all([inc(),inc()]).then(()=>console.log(n))'
```

## 見る所

- `lost` の結果は毎回違い、8000000 に届かない
- `inc` は、読む（`ldr`）・足す（`add`）・書く（`str`）の別々の命令になる
- `deadlock` は Go が気づいて終わる。`server` ではほかの goroutine が動くので気づかない
