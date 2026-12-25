# 第7章 キャッシュと記憶階層

コマンドはリポジトリのルートで実行します。時間は Apple M1、macOS 26.2、Go 1.27.5 で測ったものです。実行のたびに変わるので、倍率を見ます。ほかのアプリを閉じて測ると安定します。

## 1. キャッシュの大きさ

```
sysctl hw.perflevel0.l1dcachesize hw.perflevel0.l2cachesize hw.perflevel1.l1dcachesize hw.perflevel1.l2cachesize hw.cachelinesize
```

## 2. 階層ごとの読み出しの時間

```
go run ./cache-and-locality/latency
```

## 3. 行順と列順

```
go test -bench . -count 5 ./cache-and-locality/traverse
```

## 4. struct の並べ方

```
go run ./cache-and-locality/structsize
```

## 5. フォルスシェアリング

```
go test -bench . -count 5 ./cache-and-locality/falseshare
```

## 見る所

- `latency` は、配列が L1（128 KB）、L2 を超えるところで時間が段になって増える
- `traverse` は、n=64 では行順と列順の差がなく、n=4096 では列順が約8.5倍かかる（M1 で 7.5〜9.0倍）
- `structsize` は、フィールドの順番で 24 バイトと 16 バイトになる
- `falseshare` は、`Adjacent` が `Padded` の約5倍かかる（M1 での値）
