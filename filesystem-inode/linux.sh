#!/bin/bash
# Linux のコンテナの中で実行する。
# holdopen を裏で動かし、ファイルを rm してから /proc を見る。
(sleep 8; echo) | /demo/bin/holdopen > /tmp/hold.out &
sleep 3
cat /tmp/hold.out
PID=$(pgrep -n -x holdopen)
FILE=$(sed -n 's/^FILE: //p' /tmp/hold.out)
echo "--- rm の後の /proc/$PID/fd"
rm "$FILE"
ls -l /proc/$PID/fd | grep deleted
echo "--- Enter を送った後"
wait
tail -n 2 /tmp/hold.out
