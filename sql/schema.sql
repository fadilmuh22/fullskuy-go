CREATE TABLE users (
  id uuid PRIMARY KEY,
  name varchar(255) NOT NULL,
  email varchar(255) NOT NULL,
  password varchar NOT NULL,
  is_admin bool NOT NULL default (false)
);

CREATE TABLE posts (
  id uuid PRIMARY KEY,
  title varchar(255) NOT NULL,
  name varchar(255) NOT NULL,
  description text,
  user_id uuid NOT NULL REFERENCES users (id)
);
