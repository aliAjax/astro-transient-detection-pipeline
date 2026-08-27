CREATE TABLE IF NOT EXISTS observations(id text PRIMARY KEY, object_key text NOT NULL, sha256 text NOT NULL, size_bytes bigint NOT NULL, dataset_version text NOT NULL, imported_at timestamptz NOT NULL);
CREATE TABLE IF NOT EXISTS algorithm_versions(id text PRIMARY KEY, configuration jsonb NOT NULL, digest text NOT NULL UNIQUE, published_at timestamptz NOT NULL);
CREATE TABLE IF NOT EXISTS pipeline_jobs(id text PRIMARY KEY, exposure_id text NOT NULL REFERENCES observations(id), reference_id text, status text NOT NULL, priority integer NOT NULL, attempts integer NOT NULL, lease_owner text, lease_until timestamptz, checkpoint text, updated_at timestamptz NOT NULL);
CREATE TABLE IF NOT EXISTS candidates(id text PRIMARY KEY, exposure_id text NOT NULL REFERENCES observations(id), ra double precision, dec double precision, delta_flux double precision NOT NULL, snr double precision NOT NULL, quality jsonb NOT NULL, created_at timestamptz NOT NULL);
CREATE TABLE IF NOT EXISTS candidate_evidence(id bigserial PRIMARY KEY, candidate_id text NOT NULL REFERENCES candidates(id), stage text NOT NULL, object_key text, digest text, details jsonb NOT NULL);
CREATE INDEX IF NOT EXISTS candidate_exposure_idx ON candidates(exposure_id, snr DESC);
CREATE INDEX IF NOT EXISTS jobs_runnable_idx ON pipeline_jobs(priority DESC, updated_at) WHERE status IN ('pending','running');
