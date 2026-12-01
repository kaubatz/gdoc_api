package database

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"

	"gdoc-api/migrations"

	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Init() (*gorm.DB, error) {
	dsn := os.Getenv("POSTGRES_CONNECTION_STRING")
	if dsn == "" {
		return nil, errors.New("POSTGRES_CONNECTION_STRING não definida")
	}

	// migrations rodam por padrão; ENABLE_MIGRATIONS=false desliga
	enableMigrations := true
	if v := os.Getenv("ENABLE_MIGRATIONS"); v != "" {
		var err error
		enableMigrations, err = strconv.ParseBool(v)
		if err != nil {
			return nil, err
		}
	}

	if enableMigrations {
		if err := runMigrations(dsn); err != nil {
			return nil, err
		}
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db, nil
}

// aplica os scripts de /migrations ainda não executados
func runMigrations(dsn string) error {
	// conexão própria: o Close do migrate fecha o *sql.DB recebido
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}

	driver, err := migratepgx.WithInstance(sqlDB, &migratepgx.Config{})
	if err != nil {
		sqlDB.Close()
		return fmt.Errorf("migrations: %w", err)
	}

	source, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("migrations: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", source, "pgx5", driver)
	if err != nil {
		return fmt.Errorf("migrations: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrations: %w", err)
	}

	return nil
}
