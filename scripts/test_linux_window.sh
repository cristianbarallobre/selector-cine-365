#!/usr/bin/env bash
set -euo pipefail
export XDG_CONFIG_HOME=$(mktemp -d)
export XDG_CACHE_HOME=$(mktemp -d)
openbox >/dev/null 2>&1 &
wm=$!
trap 'kill "$wm" 2>/dev/null || true' EXIT
for cycle in 1 2 3; do
  "$1" &
  app=$!
  log="$XDG_CONFIG_HOME/Selector_Cine_365/logs/diagnostico-motor.log"
  for i in {1..120}; do
    kill -0 "$app"
    window=$(wmctrl -l | awk 'tolower($0) ~ /selector.*cine/ {print $1; exit}')
    if [[ -n "$window" ]] && grep -q "pid=$app .*interfaz ui_started" "$log" 2>/dev/null; then break; fi
    sleep .5
  done
  test -n "$window"
  grep -q "pid=$app .*interfaz ui_started" "$log"
  wmctrl -ic "$window"
  for i in {1..80}; do kill -0 "$app" 2>/dev/null || break; sleep .25; done
  if kill -0 "$app" 2>/dev/null; then echo "El motor sigue activo"; exit 1; fi
  wait "$app"
  grep -q "pid=$app .*perfil bloqueo liberado" "$log"
done
