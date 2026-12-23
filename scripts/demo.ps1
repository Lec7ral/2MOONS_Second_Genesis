# Requiere PostgreSQL + Memurai y el servidor Go escuchando en $Base.
#   powershell -ExecutionPolicy Bypass -File scripts\demo.ps1
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$OutputEncoding = [System.Text.Encoding]::UTF8
$Base = 'http://localhost:8082'
$user = 'Demo_' + (Get-Random -Minimum 1000 -Maximum 9999)
$pass = 'demo12345'

function Post-Json($path, $body, $headers = @{}) {
    $json = if ($body -is [string]) { $body } else { $body | ConvertTo-Json -Compress -Depth 6 }
    try {
        $r = Invoke-WebRequest -Method Post -Uri "$Base$path" -Headers $headers -ContentType 'application/json' -Body $json -UseBasicParsing
        return @{ ok = $true; status = [int]$r.StatusCode; data = ($r.Content | ConvertFrom-Json) }
    } catch {
        $resp = $_.Exception.Response
        $text = $_.ErrorDetails.Message
        if (-not $text -and $resp) {
            $text = (New-Object System.IO.StreamReader($resp.GetResponseStream(), [System.Text.Encoding]::UTF8)).ReadToEnd()
        }
        return @{ ok = $false; status = [int]$resp.StatusCode; error = $text }
    }
}

function Show($label, $result) {
    if ($result.ok) {
        $txt = if ($null -ne $result.data) { $result.data | ConvertTo-Json -Compress -Depth 3 } else { "(sin contenido)" }
        Write-Host "OK   $label -> $txt" -ForegroundColor Green
    }
    else { Write-Host "FAIL $label ($($result.status)) -> $($result.error)" -ForegroundColor Red }
}

$reg = Post-Json '/api/auth/register' @{ username = $user; email = "$user@demo.local"; password = $pass }
Show 'registro' $reg

$login = Post-Json '/api/auth/login' @{ username = $user; password = $pass }
Show 'login' $login
if (-not $login.ok) { exit 1 }
$auth = @{ Authorization = "Bearer $($login.data.token)" }

$me = Invoke-RestMethod -Uri "$Base/api/me" -Headers $auth
$planetID = $me.main_planet_id
Write-Host "USUARIO $($me.username) - planeta principal $planetID - aleaciones $($me.alloys)"

Show 'construir mina de metal' (Post-Json "/api/planets/$planetID/build" '{"element_id":1}' $auth)
Show 'investigar sin laboratorio (requisitos)' (Post-Json "/api/planets/$planetID/research" '{"element_id":106}' $auth)
$tag = 'D' + (Get-Random -Minimum 100 -Maximum 999)
$ally = Post-Json '/api/alliances' @{ tag = $tag; name = "Alianza $user" } $auth
Show 'crear alianza' $ally
$allianceID = $ally.data.alliance_id
Show 'chat de alianza' (Post-Json "/api/alliances/$allianceID/chat" '{"message":"Listos para despegar"}' $auth)
Show 'enviar flota sin naves (validacion)' (Post-Json "/api/planets/$planetID/fleet/send" '{"target_galaxy":1,"target_system":1,"target_position":1,"mission":3,"ships":{"202":1},"speed":10}' $auth)

$planet = Invoke-RestMethod -Uri "$Base/api/planets/$planetID" -Headers $auth
Write-Host "`nRecursos iniciales: metal=$([math]::Floor($planet.metal)) cristal=$([math]::Floor($planet.crystal)) deuterio=$([math]::Floor($planet.deuterium))"
Write-Host "Planetas: $((Invoke-RestMethod -Uri "$Base/api/planets" -Headers $auth).Count)"
Write-Host "Objetivos PVE: $((Invoke-RestMethod -Uri "$Base/api/pve/targets" -Headers $auth).Count)"
Write-Host "Informes: $((Invoke-RestMethod -Uri "$Base/api/reports" -Headers $auth).Count)"
