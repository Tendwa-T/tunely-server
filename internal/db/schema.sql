CREATE TABLE IF NOT EXISTS users (
  id UUID primary key default uuidv7(),
  email VARCHAR(255) unique not null,
  password_hash VARCHAR(255) not null,
  display_name VARCHAR(255) not null default '',
  created_at TIMESTAMPTZ default now()
);

CREATE TABLE IF NOT EXISTS listening_history (
  id UUID primary key default uuidv7(),
  user_id UUID NOT NULL References users (id) on DELETE CASCADE,
  track_title text not null,
  artist text not null,
  album text not null,
  played_at TIMESTAMPTZ default now(),
  duration_ms integer
);

CREATE TABLE IF NOT EXISTS reactions (
  id UUID primary key default uuidv7(),
  from_user_id UUID not null references users (id) on delete cascade,
  to_user_id UUID not null references users (id) on delete cascade,
  emoji TEXT not null,
  track_title TEXT,
  sent_at TIMESTAMPTZ default now(),
);

CREATE TABLE IF NOT EXISTS thumbnail_cache (
  id UUID primary key default uuidv7(),
  cache_key TEXT unique not null,
  remote_url TEXT,
  cached_at TIMESTAMPTZ default now()
);

create index if not exists idx_history_user on listening_history (user_id, played_at DESC);

create index if not exists idx_reactions_to on reactions (to_user_id, sent_at DESC);
