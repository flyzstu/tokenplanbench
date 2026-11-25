#!/bin/sh
set -eu
case "$*" in
  *"Given four services A, B, C, and D"*) answer='DACB' ;;
  *"Review this Go snippet"*) answer='os.Open error; nil file' ;;
  *"create a file named answer.txt"*) answer='done'; printf 'tokenplanbench-agent-ok' > answer.txt ;;
  *) answer='mock response' ;;
esac
printf 'mock diagnostic\n' >&2
printf '{"type":"agent_end","messages":[{"role":"assistant","stopReason":"stop","content":[{"type":"text","text":"%s"}]}]}\n' "$answer"
