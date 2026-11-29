$body = @{
    title     = 'Test Qwen API'
    completed = $false
} | ConvertTo-Json

Invoke-RestMethod `
    -Uri 'http://localhost:8080/api/tasks' `
    -Method Post `
    -ContentType 'application/json' `
    -Body $body