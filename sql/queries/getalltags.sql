-- name: GetAllTags :many
SELECT tags.name AS name, tags.id AS id, quotes_tags_link.tag_id IS NOT NULL AS checked
FROM tags
LEFT JOIN quotes_tags_link ON tags.id=quotes_tags_link.tag_id AND quotes_tags_link.quote_id=?1
ORDER BY tags.name ASC;


