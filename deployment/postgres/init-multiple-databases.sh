#!/bin/bash

set -e
set -u

# 1. read in a comma-separated list of databases
# 2. read in a comma-separated list of users
# 3. for every user create a database (for example user1 -> database1, user2 -> database2, etc)

# 1. read in a comma-separated list of databases
IFS="," read -ra databases <<< "$POSTGRES_MULTIPLE_DATABASES"

# 2. read in a comma-separated list of users
IFS="," read -ra users <<< "$POSTGRES_MULTIPLE_USERS"
IFS="," read -ra passwords <<< "$POSTGRES_MULTIPLE_PASSWORDS"

# check if both lists are equal in length
if [ ${#databases[@]} -ne ${#users[@]} ]; then
    echo "The number of databases and users must be equal"
    exit 1
fi

# 3. for every user create a database (for example user1 -> database1, user2 -> database2, etc)
for i in "${!databases[@]}"; do
    # echo "Database ${databases[$i]} for user ${users[$i]} created"

    psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
        DO
        \$\$
        BEGIN
            IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = '${users[$i]}') THEN
                CREATE ROLE ${users[$i]} LOGIN PASSWORD '${passwords[$i]}';
            ELSE
                RAISE NOTICE 'Role ${users[$i]} already exists';
            END IF;
        END
        \$\$;
        
        -- CREATE DATABASE IF NOT EXISTS ${databases[$i]};
EOSQL
    echo "Creating database ${databases[$i]} for user ${users[$i]}..."
    psql --username "$POSTGRES_USER" -tc "SELECT 1 FROM pg_database WHERE datname = '${databases[$i]}'" | grep -q 1 || psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
        CREATE DATABASE ${databases[$i]};
        GRANT ALL PRIVILEGES ON DATABASE ${databases[$i]} TO ${users[$i]};
        ALTER DATABASE ${databases[$i]} OWNER TO ${users[$i]};
EOSQL
done