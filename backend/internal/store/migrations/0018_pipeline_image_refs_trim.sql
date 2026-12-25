-- pipeline_events_legacy_image_refs, the same as in 0003 but trimming any
-- whitespace, as 0004's build_type does and the parser: btrim strips spaces
-- only. The insert trigger re-reads the payload of every row whose
-- image_refs is empty, so an entry of a lone newline, which the parser
-- drops, was stored as an image the run published. The function only: the
-- trigger calls it by name, no table is locked, stored rows stay as they are.
CREATE OR REPLACE FUNCTION pipeline_events_legacy_image_refs(p_ref VARCHAR, p_payload JSONB) RETURNS VARCHAR[]
LANGUAGE sql IMMUTABLE AS $$
    SELECT coalesce(array_agg(x.ref ORDER BY x.first), '{}')
    FROM (
        SELECT s.ref, min(s.ord) AS first
        FROM (
            SELECT regexp_replace(v.v, '^\s+|\s+$', '', 'g') AS ref, v.ord
            FROM (
                SELECT p_ref AS v, 0::bigint AS ord
                UNION ALL
                SELECT t.el #>> '{}', t.ord
                FROM jsonb_array_elements(
                         CASE WHEN jsonb_typeof(p_payload->'image_refs') = 'array'
                              THEN p_payload->'image_refs' END) WITH ORDINALITY AS t(el, ord)
                WHERE jsonb_typeof(t.el) = 'string'
            ) v
        ) s
        WHERE s.ref <> ''
        GROUP BY s.ref
    ) x
$$;
