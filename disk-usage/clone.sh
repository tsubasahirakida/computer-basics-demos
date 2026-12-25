#!/bin/zsh
# cp と cp -c で、空きがどれだけ減るかを比べる。
# 一時ディレクトリを作り、その中だけで作業して、最後に消す。
# 空き容量そのものは表示せず、前との差だけを表示する。
dir=$(mktemp -d)
cd "$dir" || exit 1

avail() { df -k . | awk 'NR==2 {print $4}'; }

# 1つ前からの空きの変化を MiB で表示する
step() {
  sync
  sleep 2
  now=$(avail)
  printf '%-24s %+5d MiB\n' "$1" $(( (now - prev) / 1024 ))
  prev=$now
}

for i in 1 2 3; do
  echo "--- ${i}回目"
  prev=$(avail)
  dd if=/dev/urandom of=big.bin bs=1m count=300 status=none
  step "300MiB を作る"
  cp big.bin copy.bin
  step "cp"
  cp -c big.bin clone.bin
  step "cp -c"
  dd if=/dev/urandom of=clone.bin bs=1m count=100 conv=notrunc status=none
  step "clone の 100MiB を上書き"
  if (( i == 3 )); then
    echo "--- du"
    du -h big.bin copy.bin clone.bin
    du -ch big.bin copy.bin clone.bin | tail -n 1
    ls -li big.bin copy.bin clone.bin | awk '{print $1, $NF}'
  fi
  rm big.bin copy.bin clone.bin
  sync
  sleep 2
done

cd / && rmdir "$dir"
