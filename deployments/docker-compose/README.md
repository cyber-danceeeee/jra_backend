# Docker Compose

From the backend project root, put the database dump at `scripts/jra.sql` and run `make run-docker`. This builds the backend image, starts MySQL 8 on `127.0.0.1:13306`, imports the dump into a new persistent data volume, and starts the backend on `127.0.0.1:8080`.

Run `make docker-credentials` from the backend root to view the generated database credentials. They are stored in this directory's ignored `.env` file. The backend container receives its database DSN through `JRA_DB_DSN`; no manual config edit is needed.

The import runs only when MySQL initializes an empty data volume. Re-running `make run-docker` keeps existing database data and credentials.
