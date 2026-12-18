#!/bin/bash
# Сквозные тесты одной командой (docs/testing/e2e-plan.md):
#   e2e/run.sh                     — поднять стек, подготовить данные, все сценарии
#   e2e/run.sh flows/01_cards.yaml — один сценарий
# Нужны: Docker (Colima), Go, Maestro, эмулятор или телефон в adb с e2e-сборкой
# приложения (API_URL=http://10.0.2.2:8080/api/v1). DEVICE — какое устройство
# (по умолчанию emulator-5554). Итоги и снимки при падении — в e2e/.out/.
set -euo pipefail
cd "$(dirname "$0")"
export JAVA_HOME="${JAVA_HOME:-/opt/homebrew/opt/openjdk@17}"
# Maestro: установщик кладёт его в ~/.maestro/bin (CI) или ~/.maestro/maestro/bin.
export PATH="$JAVA_HOME/bin:$HOME/.maestro/bin:$HOME/.maestro/maestro/bin:$PATH"
DEVICE="${DEVICE:-emulator-5554}"

./stack.sh up
python3 seed.py
args=()
while IFS='=' read -r k v; do
  [ -n "$k" ] && args+=(-e "$k=$v")
done < .seed.env

if [ $# -eq 0 ]; then set -- flows/[0-9]*.yaml; fi
failed=0
for f in "$@"; do
  ./stack.sh reset-limits # каждый сценарий входит заново — без упора в лимит кодов
  if ! maestro --device "$DEVICE" test "${args[@]}" --test-output-dir ".out/$(basename "$f" .yaml)" "$f"; then
    failed=$((failed + 1))
  fi
done
echo "e2e: $(( $# - failed ))/$# passed"
[ "$failed" -eq 0 ]
