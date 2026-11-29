$body = @{
    title     = 'Test second task'
    completed = $true
} | ConvertTo-Json

Invoke-RestMethod `
    -Uri 'http://localhost:8080/api/tasks' `
    -Method Post `
    -ContentType 'application/json' `
    -Body $body