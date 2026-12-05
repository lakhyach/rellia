DROP INDEX IF EXISTS workflow_tenant_list;
DELETE FROM workflow_definition WHERE tenant_id = '00000000-0000-7000-8000-000000000001' AND name = 'starter-echo' AND version = 1;
DROP INDEX IF EXISTS workflow_active_business_key;
CREATE UNIQUE INDEX workflow_active_business_key
  ON workflow (business_key)
  WHERE state NOT IN ('COMPLETED','FAILED','ABORTED');
ALTER TABLE workflow_definition DROP CONSTRAINT IF EXISTS workflow_definition_pkey;
ALTER TABLE workflow_definition ADD CONSTRAINT workflow_definition_pkey PRIMARY KEY (name, version);
ALTER TABLE api_idempotency DROP CONSTRAINT IF EXISTS api_idempotency_pkey;
ALTER TABLE api_idempotency ADD CONSTRAINT api_idempotency_pkey PRIMARY KEY (key);
ALTER TABLE workflow DROP COLUMN tenant_id;
ALTER TABLE workflow_definition DROP COLUMN tenant_id;
ALTER TABLE api_idempotency DROP COLUMN tenant_id;
