WITH selected AS (
    SELECT entry_id, word, word_key, phonetic, translation
    FROM public.entries
    WHERE is_active AND translation ~ '[^[:space:]]'
      AND NOT EXISTS (SELECT FROM unnest($2::text[]) AS excluded(word)
                      WHERE excluded.word = entries.word)
    ORDER BY CASE WHEN $1::bigint IS NOT NULL THEN bnc_rank END NULLS LAST, entry_id
    LIMIT $1
)
SELECT e.word, coalesce(e.phonetic,''), coalesce(e.translation,''),
       ARRAY(SELECT CASE lower(btrim(t.code))
                 WHEN 'gk'    THEN '高考'
                 WHEN 'gre'   THEN 'GRE 考试'
                 WHEN 'ielts' THEN '雅思'
                 WHEN 'zk'    THEN '中考'
                 WHEN 'cet4'  THEN '四级'
                 WHEN 'cet6'  THEN '六级'
                 WHEN 'ky'    THEN '考研'
                 WHEN 'toefl' THEN '托福'
                 ELSE coalesce(nullif(btrim(t.name), ''), t.code)
             END
             FROM public.entry_tags et
             JOIN public.tags t USING(tag_id) WHERE et.entry_id=e.entry_id ORDER BY t.code),
       /* word roots */ NULL::json AS roots
FROM selected e ORDER BY e.entry_id
