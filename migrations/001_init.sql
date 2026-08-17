CREATE TABLE IF NOT EXISTS cover_slots (
  category_id text NOT NULL,
  scene text NOT NULL,
  active_asset_id text,
  version bigint NOT NULL DEFAULT 0,
  PRIMARY KEY(category_id, scene)
);
CREATE TABLE IF NOT EXISTS cover_audit (id bigserial PRIMARY KEY, category_id text NOT NULL, scene text NOT NULL, action text NOT NULL, created_at timestamptz NOT NULL DEFAULT now());
