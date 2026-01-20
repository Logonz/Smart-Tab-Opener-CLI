#!/bin/bash

SCRIPT_DIR="$(dirname "$(readlink -f "$0")")"
cd "$SCRIPT_DIR"

echo "Building ffbridge-host into $SCRIPT_DIR/ffbridge-host/ffbridge-host.exe"
go build -o ./ffbridge-host/ffbridge-host.exe ./ffbridge-host/main.go

echo "Building open-or-focus into $SCRIPT_DIR/open-or-focus/open-or-focus.exe"
go build -o ./open-or-focus/open-or-focus.exe ./open-or-focus/main.go


# Setup native messaging host based on OS
if [[ "$(uname -s)" =~ ^(CYGWIN|MINGW|MSYS) ]]; then
  # Windows: Install native messaging host
  echo "Installing native messaging host for Windows..."
  powershell.exe -ExecutionPolicy Bypass -File "$SCRIPT_DIR/helpers/install-generate-native-host.ps1"
elif [[ "$(uname -s)" == "Darwin" ]] || [[ "$(uname -s)" == "Linux" ]]; then
  # macOS and Linux: Install manifest to ~/.mozilla/native-messaging-hosts/
  bash "$SCRIPT_DIR/setup-native-host.sh"
fi
