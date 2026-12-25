# 第3章 小数はなぜずれるか

コマンドはリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Go 1.27.5、Node.js 22.24.0 で確かめたものです。

## 1. JavaScript で誤差を見る

```
node -e 'console.log(0.1 + 0.2, 0.1 + 0.2 === 0.3); console.log(1.1 * 100)'
node -e 'console.log((0.1).toString(2))'
node -e 'console.log(2**53 + 1, 2**53 + 3)'
```

## 2. Go のプログラム

```
go run ./floating-point/bits
go run ./floating-point/sum
go run ./floating-point/money
go run ./floating-point/loss
```

見る所

- `bits`：0.5 と 0.25 の仮数は 0 だけ。0.1 は `1001` のくり返しで末尾が丸められている
- `sum`：0.1 を10回足しても 1.0 にならない
- `money`：小数で計算して切り上げると、整数の計算より 1 多い
- `loss`：足す順番で合計が変わる

## 3. 比較と NaN

```
node floating-point/near.ts
node -e 'console.log(Math.abs(0.1 + 0.2 - 0.3) < Number.EPSILON); console.log(Math.abs(1000000.1 + 0.2 - 1000000.3) < Number.EPSILON); console.log(Math.abs(1000000.1 + 0.2 - 1000000.3))'
node -e 'console.log(0 / 0, NaN === NaN, Number.isNaN(0 / 0), 1 / 0)'
node -e 'console.log(JSON.stringify({a: NaN, b: Infinity}))'
```
