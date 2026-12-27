```bash
# Run local postgres
docker run --name local-postgres -p 5433:5432 -e POSTGRES_PASSWORD=mypassword -d postgres

# Run migration
psql -h localhost -p 5433 -U postgres -d postgres -f hack/migrations/init.sql


```