package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_create_password_reset_tokens_table", Run: createPasswordResetTokensTable},
	{Name: "2025_07_24_193213_create_personal_access_tokens_table", Run: createPersonalAccessTokensTable},
	{Name: "2025_07_25_193758_create_recipes_table", Run: createRecipesTable},
	{Name: "2025_07_28_191958_create_reviews_table", Run: createReviewsTable},
}
