# Test de integración completo contra PostgreSQL real (requiere .env con DATABASE_URL).
# Crea y destruye la base aislada 2moon_integration_test.
go test -tags=integration -p 1 ./... -count=1
exit $LASTEXITCODE
