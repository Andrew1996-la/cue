CREATE SCHEMA cue;


CREATE TABLE cue.users (
    id SERIAL PRIMARY KEY,
    version BIGINT NOT NULL DEFAULT 1,
    full_name VARCHAR(100) NOT NULL CHECK (char_length(trim(full_name)) >= 3),
    phone_number VARCHAR(15) CHECK (
        phone_number ~ '^\+[0-9]+$'
        AND
        char_length(phone_number) >= 10
    )
);


CREATE TABLE cue.tasks (
    id SERIAL PRIMARY KEY,
    version BIGINT NOT NULL DEFAULT 1,
    title VARCHAR(100) NOT NULL CHECK (char_length(trim(title)) >= 1),
    description VARCHAR(1000) CHECK (char_length(trim(description)) >= 1),
    completed BOOLEAN NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ,

    CHECK (
        (completed = FALSE AND completed_at IS NULL)
        OR 
        (completed = TRUE AND completed_at IS NOT NULL AND completed_at >= created_at)
    ),

    author_user_id INTEGER NOT NULL REFERENCES cue.users (id)
);