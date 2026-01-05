-- Create databases for each service
CREATE DATABASE user_service;
CREATE DATABASE order_service;
CREATE DATABASE payment_service;

-- Create extension for UUID generation
\c user_service;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

\c order_service;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

\c payment_service;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Grant permissions
GRANT ALL PRIVILEGES ON DATABASE user_service TO postgres;
GRANT ALL PRIVILEGES ON DATABASE order_service TO postgres;
GRANT ALL PRIVILEGES ON DATABASE payment_service TO postgres;