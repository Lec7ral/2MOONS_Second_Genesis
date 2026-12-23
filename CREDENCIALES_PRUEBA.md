# Credenciales de prueba (entorno local)

Solo para desarrollo/pruebas manuales en `localhost:8082`. **No usar en producción**: el usuario `admin` se siembra con contraseña fija al arrancar y `JWT_SECRET` es de desarrollo.

| Usuario | Contraseña | Rango | Notas |
|---|---|---|---|
| `admin` | `admin` | Admin (`auth_level=2`) | Jugador completo con planeta principal propio (`Núcleo de Mando`) + panel `/api/admin/*` y vista `/admin`: editar configuración en vivo, lista de usuarios y suspender/reactivar cuentas |
| `pilot` | `pilot1234` | Jugador | Creado para pruebas manuales |
| `general` | `general1234` | Jugador | Creado para pruebas PVP |
| `scientist` | `science1234` | Jugador | Creado para pruebas de investigación |
| `TestPilot` | `secreto1234` | Jugador | Usado en pruebas de construcción, flotas, colonización, lunas, falange y puerta |
| `Demo_1688` | `demo12345` | Jugador | Generado por `scripts\demo.ps1` |
| `Demo_3519` | `demo12345` | Jugador | Generado por `scripts\demo.ps1` |
| `Demo_3277` | `demo12345` | Jugador | Generado por `scripts\demo.ps1` |
| `Demo_7393` | `demo12345` | Jugador | Generado por `scripts\demo.ps1` |
| `Demo_2095` | `demo12345` | Jugador | Generado por `scripts\demo.ps1` |
| `Renegados` | — | NPC (`auth_level=3`) | Dueño de los objetivos PVE; no tiene sesión |

Cada ejecución de `scripts\demo.ps1` crea un usuario `Demo_<4 dígitos>` con contraseña `demo12345`.

## Prueba rápida del panel admin

```powershell
$base = 'http://localhost:8082'
$token = (Invoke-RestMethod -Method Post -Uri "$base/api/auth/login" -ContentType 'application/json' -Body '{"username":"admin","password":"admin"}').token
$h = @{ Authorization = "Bearer $token" }
Invoke-RestMethod -Uri "$base/api/admin/config" -Headers $h
Invoke-RestMethod -Method Put -Uri "$base/api/admin/config" -Headers $h -ContentType 'application/json' -Body '{"game_speed":5000}'
Invoke-RestMethod -Uri "$base/api/admin/users" -Headers $h
Invoke-RestMethod -Uri "$base/api/status"
```

En el navegador: `http://localhost:5173`, iniciar sesión como `admin` / `admin` y abrir **Admin** en la cabecera.
