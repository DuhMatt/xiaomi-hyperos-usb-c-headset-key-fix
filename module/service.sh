#!/system/bin/sh
MODDIR=${0%/*}

(
  until [ "$(/system/bin/getprop sys.boot_completed)" = 1 ]; do
    sleep 2
  done
  exec "$MODDIR/keyfix"
) </dev/null >/dev/null 2>&1 &
