# Prueba end-to-end de la Matrix API (API 1) + Stats API (API 2).
# Requiere `docker compose up` corriendo previamente.
$ErrorActionPreference = 'Stop'

$base = 'http://localhost:3000'

Write-Host '1) Obteniendo token JWT desde /login...' -ForegroundColor Cyan
$login = Invoke-RestMethod -Method Post -Uri "$base/login" `
  -ContentType 'application/json' `
  -Body (@{ username = 'admin'; password = 'admin123' } | ConvertTo-Json)
$token = $login.token
Write-Host "   Token recibido (expira en $($login.expires_in)s)" -ForegroundColor Green

Write-Host '2) Enviando matriz a /api/v1/process...' -ForegroundColor Cyan
$payload = @{ matrix = @(@(1, 2, 3), @(4, 5, 6)) } | ConvertTo-Json
$result = Invoke-RestMethod -Method Post -Uri "$base/api/v1/process" `
  -Headers @{ Authorization = "Bearer $token" } `
  -ContentType 'application/json' -Body $payload

Write-Host '3) Resultado:' -ForegroundColor Cyan
$result | ConvertTo-Json -Depth 6
