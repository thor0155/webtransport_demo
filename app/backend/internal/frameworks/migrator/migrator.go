package migrator

import "api/internal/frameworks/cmder"

type MigrationRunner interface {
	Run(ctx cmder.CmderContext)
}
