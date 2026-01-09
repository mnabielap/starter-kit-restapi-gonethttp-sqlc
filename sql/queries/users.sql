-- name: CreateUser :one
INSERT INTO users (name, email, password, role)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1 LIMIT 1;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1 LIMIT 1;

-- name: GetUserRole :one
SELECT role FROM users
WHERE id = $1 LIMIT 1;

-- name: UpdateUser :one
UPDATE users
SET 
    name = COALESCE(NULLIF(@name::text, ''), name),
    email = COALESCE(NULLIF(@email::text, ''), email),
    password = COALESCE(NULLIF(@password::text, ''), password),
    is_email_verified = COALESCE(@is_email_verified::boolean, is_email_verified),
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;

-- name: ListUsersFiltered :many
SELECT * FROM users
WHERE 
    -- Role Filter: If empty, match all
    (@role_filter::text = '' OR role = @role_filter::text)
    AND (
        -- Scope: Name
        (@scope::text = 'name' AND name ILIKE '%' || @search::text || '%')
        OR
        -- Scope: Email
        (@scope::text = 'email' AND email ILIKE '%' || @search::text || '%')
        OR
        -- Scope: All or Empty
        (
             (@scope::text = '' OR @scope::text = 'all') 
             AND (name ILIKE '%' || @search::text || '%' OR email ILIKE '%' || @search::text || '%')
        )
    )
ORDER BY
    CASE WHEN @sort_column::text = 'created_at' AND @sort_direction::text = 'asc' THEN created_at END ASC,
    CASE WHEN @sort_column::text = 'created_at' AND @sort_direction::text = 'desc' THEN created_at END DESC,
    
    CASE WHEN @sort_column::text = 'name' AND @sort_direction::text = 'asc' THEN name END ASC,
    CASE WHEN @sort_column::text = 'name' AND @sort_direction::text = 'desc' THEN name END DESC,

    CASE WHEN @sort_column::text = 'email' AND @sort_direction::text = 'asc' THEN email END ASC,
    CASE WHEN @sort_column::text = 'email' AND @sort_direction::text = 'desc' THEN email END DESC,

    CASE WHEN @sort_column::text = 'role' AND @sort_direction::text = 'asc' THEN role END ASC,
    CASE WHEN @sort_column::text = 'role' AND @sort_direction::text = 'desc' THEN role END DESC
LIMIT $1 OFFSET $2;

-- name: CountUsersFiltered :one
SELECT COUNT(*) FROM users
WHERE 
    (@role_filter::text = '' OR role = @role_filter::text)
    AND (
        (@scope::text = 'name' AND name ILIKE '%' || @search::text || '%')
        OR
        (@scope::text = 'email' AND email ILIKE '%' || @search::text || '%')
        OR
        ((@scope::text = '' OR @scope::text = 'all') AND (name ILIKE '%' || @search::text || '%' OR email ILIKE '%' || @search::text || '%'))
    );