-- users table (if not exists)
create table if not exists users (
  id uuid primary key default gen_random_uuid(),
  email text unique,
  password_hash text,
  is_host boolean default false,
  created_at timestamptz default now()
);

-- plans table
create table if not exists plans (
  id uuid primary key default gen_random_uuid(),
  name text,
  max_gb integer, -- max allowed storage in GB
  price_cents_per_month integer
);

-- default plans
insert into plans (id, name, max_gb, price_cents_per_month)
  values
  (gen_random_uuid(), 'free-15gb', 15, 0)
  on conflict do nothing;

-- user plan mapping
alter table users add column plan_id uuid references plans(id) default null;

-- files table (file metadata)
create table if not exists files (
  id uuid primary key default gen_random_uuid(),
  owner_id uuid references users(id),
  filename text,
  total_size_bytes bigint,
  created_at timestamptz default now()
);

-- chunks table (file chunks)
create table if not exists chunks (
  id uuid primary key default gen_random_uuid(),
  file_id uuid references files(id),
  index int,
  hash text,
  size_bytes bigint,
  created_at timestamptz default now()
);

-- chunk locations
create table if not exists chunk_locations (
  chunk_id uuid references chunks(id),
  host_id uuid references hosts(id),
  status text default 'pending',
  primary key (chunk_id, host_id)
);

-- helper view: user_usage_bytes
create or replace view user_usage_bytes as
select owner_id, coalesce(sum(size_bytes),0) as used_bytes
from files join chunks using (file_id)
group by owner_id;
