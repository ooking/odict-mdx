(SELECT json_agg(r ORDER BY position, has_chinese DESC, root_id)
 FROM (
     SELECT root, coalesce(nullif(btrim(meaning_zh), ''), to_jsonb(wr)->>'meaning_en') AS meaning,
            (array_remove(examples, e.word_key))[1:3] AS examples,
            nullif(strpos(e.word_key, lower(nullif(btrim(root, '- '), ''))), 0) AS position,
            meaning_zh IS NOT NULL AS has_chinese, root_id
     FROM public.word_roots wr
     WHERE examples @> ARRAY[e.word_key]
     ORDER BY position NULLS LAST, has_chinese DESC, root_id
     LIMIT 8
 ) r)
