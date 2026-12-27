-- Revert only the additive, non-unique lookup indexes in this migration.
-- Retain all tables, account state, uniqueness constraints and issuer fences.
-- Apply with psql -X -v ON_ERROR_STOP=1 against a quiesced isolated target.
BEGIN;
SET LOCAL lock_timeout = '5s';
SELECT pg_advisory_xact_lock(7358421);
DO $guard$
BEGIN
  IF (SELECT max(version) FROM public.rx_schema) IS DISTINCT FROM 1 THEN
    RAISE EXCEPTION 'unsupported schema';
  END IF;
  IF EXISTS (
    SELECT FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
    WHERE c.relnamespace = 'public'::regnamespace
      AND c.relname IN ('rx_active_devices','rx_fabric_lease','rx_reports_digest','rx_delivery_lease')
      AND (i.indisunique OR i.indisprimary OR i.indisexclusion)
  ) THEN
    RAISE EXCEPTION 'unexpected constraint index';
  END IF;
END
$guard$;
DROP INDEX IF EXISTS public.rx_active_devices, public.rx_fabric_lease,
    public.rx_reports_digest, public.rx_delivery_lease;
COMMIT;
