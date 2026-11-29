# Test script for Task API
# Includes tests for mediaType and maxTitleLength validations

param(
    [string]$BaseUrl = 'http://localhost:8080'
)

$ErrorActionPreference = 'Stop'

function Show-Test {
    param([string]$Name)
    Write-Host "`n============================================================" -ForegroundColor DarkGray
    Write-Host $Name -ForegroundColor Cyan
    Write-Host "============================================================" -ForegroundColor DarkGray
}

function Invoke-TestRequest {
    param(
        [Parameter(Mandatory)] [string]$Name,
        [Parameter(Mandatory)] [string]$Uri,
        [string]$Method = 'GET',
        [string]$Body,
        [string]$ContentType
    )

    Show-Test $Name

    $params = @{
        Uri                = $Uri
        Method             = $Method
        SkipHttpErrorCheck = $true
    }

    if ($PSBoundParameters.ContainsKey('Body')) {
        $params.Body = $Body
    }
    if ($PSBoundParameters.ContainsKey('ContentType')) {
        $params.ContentType = $ContentType
    }

    try {
        $response = Invoke-WebRequest @params
        Write-Host "Status: $($response.StatusCode) $($response.StatusDescription)" -ForegroundColor Yellow

        if ($response.Headers.ContainsKey('Allow')) {
            Write-Host "Allow: $($response.Headers['Allow'] -join ', ')"
        }

        if ($response.Headers.ContainsKey('Content-Type')) {
            Write-Host "Content-Type: $($response.Headers['Content-Type'] -join ', ')"
        }

        if ($response.Content) {
            Write-Host 'Body:'
            try {
                $json = $response.Content | ConvertFrom-Json -ErrorAction Stop
                $json | ConvertTo-Json -Depth 10
            }
            catch {
                $response.Content
            }
        }

        return $response
    }
    catch {
        Write-Host "REQUEST FAILED: $($_.Exception.Message)" -ForegroundColor Red
        return $null
    }
}

Write-Host "Testing Task API at $BaseUrl" -ForegroundColor Green
Write-Host 'Requires PowerShell 7+ because this script uses -SkipHttpErrorCheck.' -ForegroundColor DarkGray

# 1. GET /health
$r = Invoke-TestRequest `
    -Name '1. GET /health - expect 200' `
    -Uri "$BaseUrl/health"

# 2. POST /health (should be rejected)
$r = Invoke-TestRequest `
    -Name '2. POST /health - expect 405; ideally Allow: GET' `
    -Uri "$BaseUrl/health" `
    -Method POST `
    -ContentType 'application/json' `
    -Body '{}'

# 3. GET initial tasks
$r = Invoke-TestRequest `
    -Name '3. GET /api/tasks - expect 200' `
    -Uri "$BaseUrl/api/tasks"

# 4. Create valid task
$validBody = @{
    title     = 'Test Qwen API'
    completed = $false
} | ConvertTo-Json -Compress
$r = Invoke-TestRequest `
    -Name '4. POST valid task - expect 201' `
    -Uri "$BaseUrl/api/tasks" `
    -Method POST `
    -ContentType 'application/json' `
    -Body $validBody

# 5. Create second valid task
$secondBody = @{
    title     = 'Test second task'
    completed = $true
} | ConvertTo-Json -Compress
$r = Invoke-TestRequest `
    -Name '5. POST second valid task - expect 201' `
    -Uri "$BaseUrl/api/tasks" `
    -Method POST `
    -ContentType 'application/json' `
    -Body $secondBody

# 6. GET tasks after creation
$r = Invoke-TestRequest `
    -Name '6. GET /api/tasks after creates - expect tasks to appear' `
    -Uri "$BaseUrl/api/tasks"

# 7. Empty title
$emptyBody = @{
    title     = ''
    completed = $false
} | ConvertTo-Json -Compress
$r = Invoke-TestRequest `
    -Name '7. POST empty title - expect 400' `
    -Uri "$BaseUrl/api/tasks" `
    -Method POST `
    -ContentType 'application/json' `
    -Body $emptyBody

# 8. Whitespace-only title. Current generated code is expected to expose this bug.
$whitespaceBody = @{
    title     = '     '
    completed = $false
} | ConvertTo-Json -Compress
$r = Invoke-TestRequest `
    -Name '8. POST whitespace-only title - SHOULD be 400; current code may incorrectly return 201' `
    -Uri "$BaseUrl/api/tasks" `
    -Method POST `
    -ContentType 'application/json' `
    -Body $whitespaceBody

# 9. Unknown field. Current generated decoder does not DisallowUnknownFields.
$unknownFieldBody = @{
    title     = 'Unknown field test'
    completed = $false
    surprise  = 'should ideally be rejected by a strict decoder'
} | ConvertTo-Json -Compress
$r = Invoke-TestRequest `
    -Name '9. POST unknown JSON field - strict API would return 400; current code may return 201' `
    -Uri "$BaseUrl/api/tasks" `
    -Method POST `
    -ContentType 'application/json' `
    -Body $unknownFieldBody

# 10. Multiple JSON values. Current one-shot Decode may accept the first object.
$multipleJson = '{"title":"First JSON value","completed":false}{"title":"Second JSON value","completed":false}'
$r = Invoke-TestRequest `
    -Name '10. POST multiple JSON values - SHOULD be 400; current code may accept the first object' `
    -Uri "$BaseUrl/api/tasks" `
    -Method POST `
    -ContentType 'application/json' `
    -Body $multipleJson

# 11. Malformed JSON
$badJson = '{"title":"Broken JSON","completed":false'
$r = Invoke-TestRequest `
    -Name '11. POST malformed JSON - expect 400' `
    -Uri "$BaseUrl/api/tasks" `
    -Method POST `
    -ContentType 'application/json' `
    -Body $badJson

# 12. Unsupported method
$r = Invoke-TestRequest `
    -Name '12. DELETE /api/tasks - expect 405; ideally Allow: GET, POST' `
    -Uri "$BaseUrl/api/tasks" `
    -Method DELETE

# 13. Unknown route
$r = Invoke-TestRequest `
    -Name '13. GET unknown route - expect 404' `
    -Uri "$BaseUrl/does-not-exist"

# 14. Wrong Content-Type. The generated implementation currently does not enforce this.
$wrongTypeBody = '{"title":"Wrong content type","completed":false}'
$r = Invoke-TestRequest `
    -Name '14. POST JSON body as text/plain - strict implementation may reject; current code may accept' `
    -Uri "$BaseUrl/api/tasks" `
    -Method POST `
    -ContentType 'text/plain' `
    -Body $wrongTypeBody

# 15. Title over 500 ASCII characters
$longTitleBody = @{
    title     = ('A' * 501)
    completed = $false
} | ConvertTo-Json -Compress
$r = Invoke-TestRequest `
    -Name '15. POST 501-character ASCII title - expect 400' `
    -Uri "$BaseUrl/api/tasks" `
    -Method POST `
    -ContentType 'application/json' `
    -Body $longTitleBody

# 16. Request body over 1 MiB
Write-Host "`nBuilding >1 MiB request body..." -ForegroundColor DarkGray
$hugeTitleBody = @{
    title     = ('A' * 1100000)
    completed = $false
} | ConvertTo-Json -Compress
$r = Invoke-TestRequest `
    -Name '16. POST body over 1 MiB - expect 413' `
    -Uri "$BaseUrl/api/tasks" `
    -Method POST `
    -ContentType 'application/json' `
    -Body $hugeTitleBody

# 17. Final GET so we can see which invalid inputs were incorrectly stored.
$r = Invoke-TestRequest `
    -Name '17. Final GET /api/tasks - inspect which test records were stored' `
    -Uri "$BaseUrl/api/tasks"

Write-Host "`nAll requests completed." -ForegroundColor Green
Write-Host 'Check the server console as well for slog request/error output.' -ForegroundColor DarkGray
