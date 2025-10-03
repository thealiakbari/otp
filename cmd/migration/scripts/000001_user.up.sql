CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;
CREATE TABLE users (
                       id uuid DEFAULT uuid_generate_v4() NOT NULL,
                       created_at timestamp with time zone NOT NULL,
                       updated_at timestamp with time zone NOT NULL,
                       deleted_at timestamp with time zone,
                       username varchar(255) not null unique,
                       phone_number varchar(20) NOT NULL unique
);