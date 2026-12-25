# 第4章 文字はバイト列

コマンドはリポジトリのルートで実行します。出力は Apple M1、macOS 26.2、Go 1.27.5、Node.js 22.24.0 で確かめたものです。

## 1. 4通りに数える

```
printf 'あa😀' | xxd
go run ./text-encoding/count
node -e 'console.log("あa😀".length, [..."あa😀"].length, Buffer.byteLength("あa😀"))'
node -e 'const s = "👨‍👩‍👧"; console.log([...s].map(c => "U+" + c.codePointAt(0).toString(16).toUpperCase()).join(" "))'
node -e 'const s = "👨‍👩‍👧"; const g = [...new Intl.Segmenter("ja", {granularity: "grapheme"}).segment(s)]; console.log(Buffer.byteLength(s), s.length, [...s].length, g.length)'
node -e 'console.log(JSON.stringify("😀".slice(0, 1)))'
```

## 2. 文字化けを起こす

```
mkdir -p text-encoding/bin
printf 'こんにちは、世界\n' > text-encoding/bin/utf8.txt
iconv -f SHIFT_JIS -t UTF-8 text-encoding/bin/utf8.txt
iconv -f UTF-8 -t SHIFT_JIS text-encoding/bin/utf8.txt > text-encoding/bin/sjis.txt
cat text-encoding/bin/sjis.txt
iconv -f SHIFT_JIS -t UTF-8 text-encoding/bin/sjis.txt
```

## 3. 正規化

```
node -e 'const a = "\u304C", b = "\u304B\u3099"; console.log(a, b, a === b, a.length, b.length, a === b.normalize("NFC"))'
```

## 4. エンディアン

```
printf 'あ' | iconv -f UTF-8 -t UTF-16LE | xxd
printf 'あ' | iconv -f UTF-8 -t UTF-16BE | xxd
go run ./text-encoding/endian
```

見る所

- `count`：`len` は 8、コードポイントは 3。途中で切ると UTF-8 として正しくなくなる
- 文字化け：UTF-8 のファイルを Shift_JIS として読むと別の漢字になる
- `endian`：この CPU はリトルエンディアン
