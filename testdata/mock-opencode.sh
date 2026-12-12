#!/bin/sh
set -eu
case "$*" in
  *"Given four services A, B, C, and D"*) answer='DACB' ;;
  *"Review this Go snippet"*) answer='os.Open error; nil file' ;;
  *"create a file named answer.txt"*) answer='done'; printf 'tokenplanbench-agent-ok' > answer.txt ;;
  *) answer='mock opencode response' ;;
esac
printf 'mock opencode diagnostic\n' >&2
printf '{"type":"step_start","part":{"type":"step-start"}}\n'
printf '{"type":"text","part":{"type":"text","text":"%s"}}\n' "$answer"
printf '{"type":"step_finish","part":{"type":"step-finish","reason":"stop"}}\n'
