-- Supabase can offer every table in "public" through a web API. Row level security
-- with no policies closes that door. This app connects as the owner of the tables,
-- which is not affected.
ALTER TABLE settings       ENABLE ROW LEVEL SECURITY;
ALTER TABLE categories     ENABLE ROW LEVEL SECURITY;
ALTER TABLE products       ENABLE ROW LEVEL SECURITY;
ALTER TABLE slides         ENABLE ROW LEVEL SECURITY;
ALTER TABLE sessions       ENABLE ROW LEVEL SECURITY;
ALTER TABLE admin_password ENABLE ROW LEVEL SECURITY;
ALTER TABLE migrations     ENABLE ROW LEVEL SECURITY;
