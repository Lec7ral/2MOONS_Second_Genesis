# 2MOONS: Second Genesis

Port modernizado del PBBG 2Moons a **Go + SvelteKit + PostgreSQL + Redis**: motor de juego completo, API REST/WebSocket, eventos persistentes e interfaz de consola orbital.

## Arranque

```powershell
# 1. Servicios (o instala PostgreSQL y Memurai localmente)
docker compose up -d

# 2. Configuración
Copy-Item .env.example .env          # ajusta JWT_SECRET y DATABASE_URL
Copy-Item frontend/.env.example frontend/.env

# 3. Esquema (BD nueva) o migraciones (BD existente)
$env:PGPASSWORD = 'ok'
& 'C:\Dev\DB\Postgres\bin\psql.exe' -h localhost -U postgres -d 2moon_sg -f schema.sql
# o: Get-ChildItem migrations\*.sql | Sort-Object Name | % { psql $env:DATABASE_URL -f $_ }

# 4. Servidor y cliente
go run .
cd frontend; npm install; npm run dev
```

## Módulos implementados

- **Cuentas y sesión**: registro con bcrypt, login JWT, middleware de autorización.
- **Economía**: producción exponencial, energía, temperatura, almacenamiento, ticker atómico en vivo por WebSocket.
- **Construcción e investigación**: colas con costes/tiempos del original, requisitos tecnológicos, worker transaccional con reintentos y dead-letter.
- **Astillero**: naves y defensas, cola encadenada.
- **Flotas (9 misiones)**: transporte, ataque, despliegue, espionaje, colonización, reciclaje, expedición, destrucción de luna y más.
- **Combate**: escudos, casco, fuego rápido, botín y escombros.
- **Lunas**: creación/destrucción, base lunar, falange y puerta de salto.
- **PVE**: Frente Fronterizo con objetivos Renegados y aleaciones extrañas.
- **Alianzas**: fundar/unirse/salir, rangos y permisos, chat.

## Verificación

```powershell
powershell -ExecutionPolicy Bypass -File scripts\verify.ps1           # build, vet, tests Go y Svelte
powershell -ExecutionPolicy Bypass -File scripts\test-integration.ps1 # ciclo de juego contra PostgreSQL real
powershell -ExecutionPolicy Bypass -File scripts\demo.ps1             # demo HTTP contra el servidor
node scripts\generate-art.mjs                                        # regenera los SVG de frontend/static/images
```
