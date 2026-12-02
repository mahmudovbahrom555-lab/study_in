#!/bin/bash
# Автотесты MaMu на подключённом телефоне (adb). Коды тестовых аккаунтов —
# из ~/mamu-learn-keys/test_accounts, в репозитории их нет.
#   ./run.sh                 — все сценарии
#   ./run.sh 02_join_request.yaml
set -euo pipefail
cd "$(dirname "$0")"
export JAVA_HOME="${JAVA_HOME:-/opt/homebrew/opt/openjdk@17}"
export PATH="$JAVA_HOME/bin:$HOME/.maestro/maestro/bin:$PATH"
args=()
while IFS='=' read -r k v; do
  [[ $k =~ ^[A-Z_]+$ ]] && args+=(-e "$k=$v")
done < "$HOME/mamu-learn-keys/test_accounts"
if [ $# -eq 0 ]; then set -- 01_group_lifecycle.yaml 02_join_request.yaml 03_student_views.yaml; fi
for f in "$@"; do
  # Чистый старт: данные приложения стираются, запуск — через adb.
  adb shell pm clear uz.mamulearn.app >/dev/null
  adb shell am start -W -n uz.mamulearn.app/.MainActivity >/dev/null
  # Помощник Maestro не переустанавливаем: на MIUI каждая установка просит
  # подтверждения на телефоне. Первый раз (или после удаления) — нажать «Установить».
  if adb shell pm list packages | grep -q dev.mobile.maestro; then
    maestro test --no-reinstall-driver "${args[@]}" "$f"
  else
    maestro test "${args[@]}" "$f"
  fi
done
