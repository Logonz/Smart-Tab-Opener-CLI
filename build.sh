#!/bin/bash

SCRIPT_DIR="$(dirname "$(readlink -f "$0")")"
cd "$SCRIPT_DIR"

# Setup native messaging host based on OS
if [[ "$(uname -s)" =~ ^(CYGWIN|MINGW|MSYS) ]]; then
  echo "Building ffbridge-host into $SCRIPT_DIR/ffbridge-host/ffbridge-host.exe"
  go build -o ./ffbridge-host/ffbridge-host.exe ./ffbridge-host

  echo "Building open-or-focus into $SCRIPT_DIR/open-or-focus/open-or-focus.exe"
  go build -ldflags="-H windowsgui" -o ./open-or-focus/open-or-focus.exe ./open-or-focus
elif [[ "$(uname -s)" == "Darwin" ]] || [[ "$(uname -s)" == "Linux" ]]; then
  echo "Building ffbridge-host into $SCRIPT_DIR/ffbridge-host/ffbridge-host"
  go build -o ./ffbridge-host/ffbridge-host ./ffbridge-host

  echo "Building open-or-focus into $SCRIPT_DIR/open-or-focus/open-or-focus"
  go build -o ./open-or-focus/open-or-focus ./open-or-focus
fi
