package store

import (
	"context"

	"github.com/sj14/darts-o-mat/internal/server/domain/site"
)

// SiteSettings returns the admin's settings of the server.
func (store *Store) SiteSettings(ctx context.Context) (site.Settings, error) {
	return oneDomain(databaseOf(store).SiteSettings.Find(ctx, int64(1)))
}

// SetSiteSettings stores the admin's settings of the server.
func (store *Store) SetSiteSettings(ctx context.Context, s site.Settings) error {
	row := siteSettingsRow(s)
	row.ID = 1
	return databaseOf(store).SiteSettings.Update(ctx, &row)
}
