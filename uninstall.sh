#!/bin/bash

SCRIPT_DIR="$(dirname "$(readlink -f "$0")")"
cd "$SCRIPT_DIR"

# Uninstall native messaging host based on OS
if [[ "$(uname -s)" =~ ^(CYGWIN|MINGW|MSYS) ]]; then
  # Windows: Uninstall native messaging host
  echo "Uninstalling native messaging host for Windows..."
  powershell.exe -ExecutionPolicy Bypass -File "$SCRIPT_DIR/helpers/uninstall-native-host.ps1"
elif [[ "$(uname -s)" == "Darwin" ]] || [[ "$(uname -s)" == "Linux" ]]; then
  # macOS and Linux: Remove manifest from ~/.mozilla/native-messaging-hosts/
  MANIFEST_NAME="com.github.logonz.firefoxbridge.json"
  NATIVE_HOSTS_DIR="$HOME/.mozilla/native-messaging-hosts"
  MANIFEST_PATH="$NATIVE_HOSTS_DIR/$MANIFEST_NAME"

  if [ -f "$MANIFEST_PATH" ]; then
    rm "$MANIFEST_PATH"
    echo "Native messaging host manifest removed"
    echo "  Removed: $MANIFEST_PATH"
  else
    echo "Manifest not found at: $MANIFEST_PATH"
    exit 1
  fi
fi
