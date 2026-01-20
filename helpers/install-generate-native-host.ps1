# Get the directory where this script is located
$script_dir = Split-Path -Parent -Path $MyInvocation.MyCommand.Definition
$repo_root = Split-Path -Parent -Path $script_dir
$ffbridge_dir = Join-Path $repo_root "ffbridge-host"
$executable_path = Join-Path $ffbridge_dir "ffbridge-host.exe"
$json_path = Join-Path $ffbridge_dir "com.github.logonz.firefoxbridge.json"

# Escape backslashes for JSON (double them for proper JSON escaping)
$escaped_executable_path = $executable_path -replace '\\', '\\\\'

# Generate the manifest JSON file
$json_content = @"
{
  "name": "com.github.logonz.firefoxbridge",
  "description": "Firefox Open-or-Focus bridge",
  "path": "$escaped_executable_path",
  "type": "stdio",
  "allowed_extensions": ["firefoxbridge@github.logonz"]
}
"@

Set-Content -Path $json_path -Value $json_content -Encoding UTF8
Write-Host "Generated manifest: $json_path"

# Escape backslashes for registry format (double them for .reg files)
$escaped_json_path = $json_path -replace '\\', '\\\\'

# Create the install registry file content
$install_reg_content = @"
Windows Registry Editor Version 5.00

[HKEY_CURRENT_USER\Software\Mozilla\NativeMessagingHosts\com.github.logonz.firefoxbridge]
@="$escaped_json_path"
"@

# Create the uninstall registry file content
$uninstall_reg_content = @"
Windows Registry Editor Version 5.00

[-HKEY_CURRENT_USER\Software\Mozilla\NativeMessagingHosts\com.github.logonz.firefoxbridge]
"@

# Write to the .reg files to the repo root for easy access
$install_file = Join-Path $repo_root "../install.reg"
$uninstall_file = Join-Path $repo_root "../uninstall.reg"

Set-Content -Path $install_file -Value $install_reg_content -Encoding UTF8
Set-Content -Path $uninstall_file -Value $uninstall_reg_content -Encoding UTF8

Write-Host "Registry files created:"
Write-Host "  Install:   $install_file"
Write-Host "  Uninstall: $uninstall_file"
Write-Host ""

# Try to install registry entry directly to HKCU
$hostKey = "HKCU:\Software\Mozilla\NativeMessagingHosts\com.github.logonz.firefoxbridge"

try {
  # Ensure the key exists
  New-Item -Path $hostKey -Force -ErrorAction Stop | Out-Null

  # Set default value to the manifest path
  Set-ItemProperty -Path $hostKey -Name "(Default)" -Value $json_path -Force -ErrorAction Stop

  Write-Host "Successfully installed native messaging host registry key"
  Write-Host "  Path: $hostKey"
  Write-Host "  (Default) = $json_path"
} catch {
  Write-Host "Could not install registry key automatically: $_"
  Write-Host ""
  Write-Host "Please install manually:"
  Write-Host "  1. Right-click $install_file"
  Write-Host "  2. Select 'Merge'"
  Write-Host "  3. Confirm the prompt"
  Write-Host ""
  Write-Host "To uninstall later, right-click $uninstall_file and select 'Merge'"
}
