param(
  [string]$BaseUrl = "https://rellia-workflow.vercel.app/api/v1/sandbox"
)

$ErrorActionPreference = "Stop"
$sessionResponse = Invoke-RestMethod -Method Post -Uri "$BaseUrl/sessions" -ContentType "application/json" -Body "{}" -TimeoutSec 90
$sandboxToken = $sessionResponse.token
if ([string]::IsNullOrWhiteSpace($sandboxToken)) { throw "The API did not return a sandbox session token." }

$headers = @{ "X-Rellia-Sandbox-Token" = $sandboxToken }
$results = foreach ($scenario in @("success", "retry", "compensate")) {
  $payload = @{ scenario = $scenario; city = "singapore" } | ConvertTo-Json -Compress
  $headers["Idempotency-Key"] = [guid]::NewGuid().ToString("N")
  $timer = [System.Diagnostics.Stopwatch]::StartNew()
  $run = Invoke-RestMethod -Method Post -Uri "$BaseUrl/runs" -Headers $headers -ContentType "application/json" -Body $payload -TimeoutSec 90
  $timer.Stop()
  [pscustomobject]@{
    Scenario = $scenario
    State = $run.state
    ResponseMs = [math]::Round($timer.Elapsed.TotalMilliseconds, 1)
    Events = @($run.events).Count
    Steps = @($run.steps).Count
  }
}

$results | Format-Table -AutoSize
Write-Output "Session expires at $($sessionResponse.expires_at). Token and run identifiers were not printed."
