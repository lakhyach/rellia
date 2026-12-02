-- The public Supabase project installs an event-trigger helper which enables
-- RLS on newly-created public tables. It must remain installed for that job,
-- but direct PostgREST callers do not need permission to invoke it as an RPC.
DO $$
DECLARE role_name text;
BEGIN
  IF to_regprocedure('public.rls_auto_enable()') IS NOT NULL THEN
    REVOKE ALL ON FUNCTION public.rls_auto_enable() FROM PUBLIC;
    FOR role_name IN SELECT rolname FROM pg_roles WHERE rolname IN ('anon', 'authenticated') LOOP
      EXECUTE format('REVOKE ALL ON FUNCTION public.rls_auto_enable() FROM %I', role_name);
    END LOOP;
  END IF;
END $$;

-- The append-only guard is called by PostgreSQL triggers; application roles
-- have no reason to call the trigger function directly. Pin its search path
-- and remove the public RPC grant while preserving both installed triggers.
ALTER FUNCTION public.forbid_ledger_mutation() SET search_path = pg_catalog;
REVOKE ALL ON FUNCTION public.forbid_ledger_mutation() FROM PUBLIC;
DO $$
DECLARE role_name text;
BEGIN
  FOR role_name IN SELECT rolname FROM pg_roles WHERE rolname IN ('anon', 'authenticated') LOOP
    EXECUTE format('REVOKE ALL ON FUNCTION public.forbid_ledger_mutation() FROM %I', role_name);
  END LOOP;
END $$;
