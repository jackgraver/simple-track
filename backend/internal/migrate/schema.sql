-- Describes the public schema, one row per object, for comparing two databases: `migrate rehearse --drift`
-- and TestLandedThenNew. Run it with an empty search_path, so names are always qualified. Column order
-- is left out on purpose: it differs when migrations ran in another order, and nothing depends on it.
SELECT line FROM (
  SELECT format('table %s kind=%s rls=%s force_rls=%s', c.oid::regclass, c.relkind, c.relrowsecurity, c.relforcerowsecurity) AS line
    FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'v', 'm')
  UNION ALL
  SELECT format('column %s.%s %s%s default=%s', c.oid::regclass, a.attname, format_type(a.atttypid, a.atttypmod),
                CASE WHEN a.attnotnull THEN ' not null' END, pg_get_expr(d.adbin, d.adrelid))
    FROM pg_catalog.pg_class c
    JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped
    LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = c.oid AND d.adnum = a.attnum
    WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p', 'v', 'm')
  UNION ALL
  SELECT format('constraint %s.%s %s', conrelid::regclass, conname, pg_get_constraintdef(oid))
    FROM pg_catalog.pg_constraint WHERE connamespace = 'public'::regnamespace AND conrelid <> 0
  UNION ALL
  SELECT format('index %s', indexdef) FROM pg_catalog.pg_indexes WHERE schemaname = 'public'
  UNION ALL
  SELECT format('trigger %s', pg_get_triggerdef(oid)) FROM pg_catalog.pg_trigger WHERE NOT tgisinternal
  UNION ALL
  SELECT format('policy %s.%s %s %s %s using=%s check=%s', tablename, policyname, permissive, roles, cmd, qual, with_check)
    FROM pg_catalog.pg_policies WHERE schemaname = 'public'
  UNION ALL
  SELECT format('function %s', pg_get_functiondef(p.oid)) FROM pg_catalog.pg_proc p
    WHERE p.pronamespace = 'public'::regnamespace AND p.prokind IN ('f', 'p')
      AND NOT EXISTS (SELECT FROM pg_catalog.pg_depend d WHERE d.objid = p.oid AND d.deptype = 'e')
  UNION ALL
  SELECT format('view %s %s', c.oid::regclass, pg_get_viewdef(c.oid))
    FROM pg_catalog.pg_class c WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('v', 'm')
) s ORDER BY line COLLATE "C"
