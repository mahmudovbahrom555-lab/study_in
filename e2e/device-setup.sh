#!/bin/bash
# Готовит эмулятор к сквозным тестам: ставит e2e-сборку и русский язык
# (сценарии проверяют русские тексты). Одинаково локально и в CI.
#   e2e/device-setup.sh path/to/app-debug.apk
set -euo pipefail
APK="$1"
DEVICE="${DEVICE:-emulator-5554}"
adb -s "$DEVICE" wait-for-device
adb -s "$DEVICE" install -r "$APK" >/dev/null

if [ "$(adb -s "$DEVICE" shell getprop persist.sys.locale | tr -d '\r')" != "ru-RU" ]; then
  adb -s "$DEVICE" root >/dev/null
  adb -s "$DEVICE" wait-for-device
  adb -s "$DEVICE" shell "setprop persist.sys.locale ru-RU; setprop ctl.restart zygote"
  # Перезапуск системы: ждём, пока снова загрузится.
  sleep 5
  until [ "$(adb -s "$DEVICE" shell getprop sys.boot_completed 2>/dev/null | tr -d '\r')" = "1" ]; do sleep 2; done
fi
echo "device ready: $DEVICE, $(adb -s "$DEVICE" shell getprop persist.sys.locale | tr -d '\r')"
