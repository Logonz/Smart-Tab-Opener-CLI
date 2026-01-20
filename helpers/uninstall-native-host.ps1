# Uninstall native messaging host registry entry

$hostKey = "HKCU:\Software\Mozilla\NativeMessagingHosts\com.github.logonz.firefoxbridge"

try {
  Remove-Item -Path $hostKey -Recurse -Force -ErrorAction Stop
  Write-Host "Uninstalled native messaging host registry key:"
  Write-Host "  Removed: $hostKey"
} catch {
  Write-Host "Registry key not found or error removing it: $_"
  Write-Host "The native messaging host may not be installed."
}
