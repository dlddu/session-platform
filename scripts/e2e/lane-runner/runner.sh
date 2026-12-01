#!/bin/sh
set -eu
# Only the monitor HOME explicitly opted into this kind scenario uses scripted model output.
gate="$HOME/.e2e-result-monitor"
if [ ! -d "$gate" ]; then
  exec /usr/local/bin/codex-runner "$@"
fi
while [ "$#" -gt 0 ] && [ "$1" != "--" ]; do shift; done
if [ "$#" -ne 2 ]; then exec /usr/local/bin/codex-runner "$@"; fi
# Hold the first model reply until the test has observed both real lanes busy.
while [ ! -f "$gate/release" ]; do sleep 1; done
exec node -e 'console.log(JSON.stringify({type:"item.completed",item:{type:"agent_message",phase:"final_answer",text:"Observed monitor instruction: "+process.argv[1]}}))' -- "$2"
