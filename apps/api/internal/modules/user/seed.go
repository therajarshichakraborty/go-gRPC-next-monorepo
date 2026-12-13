/*
User seed data.

Idempotently inserts the demo users used by the search feature. It runs on startup
when DATABASE_RUN_SEEDERS is true and is skipped automatically if the user module
is disabled.
*/
package user

import "context"

var seedUsers = []User{
	{Name: "Alex Johnson", Email: "alex.johnson@example.com", Role: "Software Engineer"},
	{Name: "Priya Sharma", Email: "priya.sharma@example.com", Role: "Product Manager"},
	{Name: "Marcus Chen", Email: "marcus.chen@example.com", Role: "DevOps Engineer"},
	{Name: "Sofia Rodriguez", Email: "sofia.rodriguez@example.com", Role: "UI/UX Designer"},
	{Name: "Ethan Williams", Email: "ethan.williams@example.com", Role: "Data Scientist"},
}

func (m *Module) Seed(ctx context.Context) error {
	return m.repository.InsertMany(ctx, seedUsers)
}
