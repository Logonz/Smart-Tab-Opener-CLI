#!/bin/bash

# Setup native messaging host for Firefox on Linux/macOS

SCRIPT_DIR="$(dirname "$(readlink -f "$0")")"
MANIFEST_NAME="com.example.ffbridge.json"
HOST_EXECUTABLE="ffbridge-host"

# Determine the native messaging hosts directory based on OS
NATIVE_HOSTS_DIR="$HOME/.mozilla/native-messaging-hosts"

# Create the directory if it doesn't exist
mkdir -p "$NATIVE_HOSTS_DIR"

# Get the absolute path to the host executable
if [[ "$(uname -s)" == "Darwin" ]]; then
  # macOS - build outputs .exe extension
  HOST_PATH="$SCRIPT_DIR/$HOST_EXECUTABLE.exe"
else
  # Linux - no extension
  HOST_PATH="$SCRIPT_DIR/$HOST_EXECUTABLE"
fi

# Create a temporary manifest with the correct path
TEMP_MANIFEST=$(mktemp)
cat > "$TEMP_MANIFEST" <<EOF
{
  "name": "com.example.ffbridge",
  "description": "Firefox Open-or-Focus bridge",
  "path": "$HOST_PATH",
  "type": "stdio",
  "allowed_extensions": ["open-or-focus@example.local"]
}
EOF

# Copy the manifest to the native messaging hosts directory
cp "$TEMP_MANIFEST" "$NATIVE_HOSTS_DIR/$MANIFEST_NAME"
rm "$TEMP_MANIFEST"

# Make the host executable
chmod +x "$HOST_PATH"

echo "✓ Native messaging host manifest installed"
echo "  Location: $NATIVE_HOSTS_DIR/$MANIFEST_NAME"
echo "  Host path: $HOST_PATH"
