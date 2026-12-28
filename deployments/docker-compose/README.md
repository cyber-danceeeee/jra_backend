# Docker Compose

From the backend project root, put the database dump at `scripts/jra.sql` and run `make run-docker`. This builds the backend image, starts MySQL 8 on `127.0.0.1:13306`, imports the dump into a new persistent data volume, and starts the backend on `127.0.0.1:8080`.

Run `make docker-credentials` from the backend root to view the generated database credentials. They are stored in this directory's ignored `.env` file for the MySQL container. The deployment script adds missing Nacos variables to this file; fill in `NACOS_PASSWORD` before deploying. See `.env.example` for all six Nacos fields. Changing the Nacos address or identifiers only requires updating `.env` and recreating the backend container, not rebuilding the image. The backend's database DSN comes only from Nacos. Set the Nacos MySQL host to `mysql:3306` for this Compose network.

The import runs only when MySQL initializes an empty data volume. Re-running `make run-docker` keeps existing database data and credentials.
