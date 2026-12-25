#!/bin/sh
# Linux のコンテナの中で実行する。コンテキストスイッチの回数を比べる。
sh -c 'while :; do :; done' &
busy1=$!
sh -c 'while :; do :; done' &
busy2=$!
sh -c 'while :; do sleep 0.01; done' &
waiter=$!

sleep 3

echo "計算し続けるシェル:"
grep ctxt /proc/$busy1/status
echo "待ってばかりのシェル:"
grep ctxt /proc/$waiter/status

kill $busy1 $busy2 $waiter
