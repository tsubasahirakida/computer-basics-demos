# 第8章 CPU の速さを決めるもの

コマンドはリポジトリのルートで実行します。時間は Apple M1、macOS 26.2、Go 1.27.5 で測ったものです。実行のたびに変わるので、倍率を見ます。ほかのアプリを閉じて測ると安定します。

## 1. 命令の数と CPI

```
go build -o cpu-performance/bin/cpi ./cpu-performance/cpi
/usr/bin/time -l ./cpu-performance/bin/cpi chain
/usr/bin/time -l ./cpu-performance/bin/cpi independent
```

## 2. 分岐予測

```
go test -bench . -count 5 ./cpu-performance/branch
go test -c -o cpu-performance/bin/branch.test ./cpu-performance/branch
go tool objdump -gnu -s 'branch\.count$' cpu-performance/bin/branch.test
go tool objdump -gnu -s 'branch\.sumIf$' cpu-performance/bin/branch.test
```

## 3. アムダールの法則

```
go run ./cpu-performance/amdahl
```

## 4. 高性能コアと高効率コア

```
sysctl hw.perflevel0.name hw.perflevel0.physicalcpu hw.perflevel1.name hw.perflevel1.physicalcpu
taskpolicy -b /usr/bin/time -l ./cpu-performance/bin/cpi independent
```

最後のコマンドは、ほかの処理が多いと数十秒以上かかることがあります。

## 見る所

- `chain` と `independent` は命令の数がほぼ同じで、サイクル数が約4倍違う（M1 での値）
- `branch` の `count` は、ばらばらの順が並べ替えた順の約2.7倍かかる。`b.cc` が残っている。`sumIf` は `csel` になり、順番による差がほとんどない
- `amdahl` は、4コアまで式に近く、8コアでは式より下になる
- `taskpolicy -b` を付けると、`user` の時間が約1.8倍になる
