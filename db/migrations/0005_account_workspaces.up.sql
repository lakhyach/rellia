-- Account-scoped workspaces for the public Rellia cockpit.
ALTER TABLE workflow ADD COLUMN tenant_id UUID;
ALTER TABLE workflow_definition ADD COLUMN tenant_id UUID;
ALTER TABLE api_idempotency ADD COLUMN tenant_id UUID;

-- Existing operator-owned records remain in a fixed system workspace.
UPDATE workflow SET tenant_id = '00000000-0000-7000-8000-000000000001';
UPDATE workflow_definition SET tenant_id = '00000000-0000-7000-8000-000000000001';
UPDATE api_idempotency SET tenant_id = '00000000-0000-7000-8000-000000000001';

ALTER TABLE workflow ALTER COLUMN tenant_id SET NOT NULL;
ALTER TABLE workflow_definition ALTER COLUMN tenant_id SET NOT NULL;
ALTER TABLE api_idempotency ALTER COLUMN tenant_id SET NOT NULL;

DROP INDEX IF EXISTS workflow_active_business_key;
CREATE UNIQUE INDEX workflow_active_business_key
  ON workflow (tenant_id, business_key)
  WHERE state NOT IN ('COMPLETED','FAILED','ABORTED');

ALTER TABLE workflow_definition DROP CONSTRAINT IF EXISTS workflow_definition_pkey;
ALTER TABLE workflow_definition ADD CONSTRAINT workflow_definition_pkey PRIMARY KEY (tenant_id, name, version);

ALTER TABLE api_idempotency DROP CONSTRAINT IF EXISTS api_idempotency_pkey;
ALTER TABLE api_idempotency ADD CONSTRAINT api_idempotency_pkey PRIMARY KEY (tenant_id, key);
CREATE INDEX workflow_tenant_list ON workflow (tenant_id, id DESC);

-- A runnable, honest starter definition for a new account. The deployed
-- worker registers the documented deterministic echo participant.
INSERT INTO workflow_definition (tenant_id, name, version, steps, status)
VALUES ('00000000-0000-7000-8000-000000000001', 'starter-echo', 1,
        '[{"type":"echo"}]'::jsonb, 'ACTIVE');
