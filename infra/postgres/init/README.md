# Postgres init scripts

Mounted read-only at `/docker-entrypoint-initdb.d` in the `postgres` service. The official image runs them
**once**, on the first start of an empty data volume (`pgdata`). Later changes need a manual migration, not an
edit here.

Rules:

- One database per service, named after the service: `<svc>`.
- Two roles per service: `<svc>_owner` (owns the database and runs migrations) and `<svc>_app` (runtime user, DML
  only). Passwords come from secret files (`/run/secrets/<name>`, see infra/README.md Secrets), never from these scripts.
- Files per service: `NN-<svc>.sql` (database and roles), then a `.sh` with a higher prefix for the passwords (below).
  The two-digit prefix sets the order; scripts run in name order.
- The official image runs only `*.sh`, `*.sql` and `*.sql.gz` files. Keep this README here; it is ignored.

The folder is empty until the first service has a database. Example for a service `orders`, to copy when needed:

```sql
-- 10-orders.sql
CREATE ROLE orders_owner LOGIN;
CREATE ROLE orders_app LOGIN;
CREATE DATABASE orders OWNER orders_owner;
REVOKE ALL ON DATABASE orders FROM PUBLIC;
GRANT CONNECT ON DATABASE orders TO orders_app;
```

A `.sql` file cannot read files, so set the passwords in a shell script with a later prefix (for example
`11-orders.sh`) that reads `/run/secrets/<name>` and runs `ALTER ROLE ... PASSWORD` through `psql`. Each password file
must also be listed under the `postgres` service's `secrets:` in `infra/compose/compose.yaml`. Never write a password
into a script. The scripts run only on an empty volume in every environment (local, dev and prod), so a service added
later needs its database created by hand
([`ARCHITECTURE.md` §13](../../../ARCHITECTURE.md#13-deferred-components-and-trigger-conditions)).
Document any change in the owning service's `README.md`.
