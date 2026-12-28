-- Text and image settings. A missing row means "use the default from settings.go".
CREATE TABLE settings (
  key   text PRIMARY KEY,
  value text NOT NULL
);

CREATE TABLE categories (
  id          text PRIMARY KEY,
  position    integer NOT NULL DEFAULT 0,
  name        text NOT NULL,
  name_en     text NOT NULL DEFAULT '',
  note        text NOT NULL DEFAULT '',
  price_text  text NOT NULL DEFAULT '',
  image       text NOT NULL DEFAULT '',
  description text NOT NULL DEFAULT ''
);

CREATE TABLE products (
  id          text PRIMARY KEY,
  position    integer NOT NULL DEFAULT 0,
  name        text NOT NULL,
  name_en     text NOT NULL DEFAULT '',
  category    text NOT NULL REFERENCES categories (id) ON UPDATE CASCADE,
  price       integer NOT NULL CHECK (price >= 0),
  old_price   integer NOT NULL DEFAULT 0 CHECK (old_price >= 0),
  badge       text NOT NULL DEFAULT '' CHECK (badge IN ('', 'new', 'hot', 'sale')),
  in_stock    boolean NOT NULL DEFAULT true,
  hidden      boolean NOT NULL DEFAULT false,
  images      text[] NOT NULL DEFAULT '{}', -- bucket keys; the first is the main photo
  video       text NOT NULL DEFAULT '',
  fabric      text NOT NULL DEFAULT '',
  sizes       text[] NOT NULL DEFAULT '{}',
  colors      text[] NOT NULL DEFAULT '{}',
  description text NOT NULL DEFAULT '',
  tags        text[] NOT NULL DEFAULT '{}',
  care        text NOT NULL DEFAULT ''
);
CREATE INDEX products_category ON products (category);

-- The big sliding pictures at the top of the home page.
CREATE TABLE slides (
  id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  position     integer NOT NULL DEFAULT 0,
  hidden       boolean NOT NULL DEFAULT false,
  image        text NOT NULL,
  alt          text NOT NULL DEFAULT '',
  light        boolean NOT NULL DEFAULT false, -- light picture: use dark text
  focus        integer NOT NULL DEFAULT 60 CHECK (focus BETWEEN 0 AND 100),        -- left-right focus on desktop, %
  focus_mobile integer NOT NULL DEFAULT 60 CHECK (focus_mobile BETWEEN 0 AND 100),
  kicker       text NOT NULL DEFAULT '',
  heading      text NOT NULL DEFAULT '',
  script       text NOT NULL DEFAULT '',
  button_text  text NOT NULL DEFAULT '',
  button_link  text NOT NULL DEFAULT '',
  button_style text NOT NULL DEFAULT 'light' CHECK (button_style IN ('light', 'primary'))
);

-- Admin logins. Only a hash of each session token is stored.
CREATE TABLE sessions (
  token_hash bytea PRIMARY KEY,
  expires_at timestamptz NOT NULL
);

-- One admin. No row means the password is still ADMIN_TOKEN from .env.
CREATE TABLE admin_password (
  only_row boolean PRIMARY KEY DEFAULT true CHECK (only_row),
  hash     text NOT NULL
);
