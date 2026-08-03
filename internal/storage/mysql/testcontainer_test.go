//go:build integration

package mysql

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcmysql "github.com/testcontainers/testcontainers-go/modules/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	integrationDBOnce    sync.Once
	integrationContainer *tcmysql.MySQLContainer
	integrationSQLDB     *sql.DB
	integrationGormDB    *gorm.DB
	integrationDBErr     error
)

func TestMain(m *testing.M) {
	code := m.Run()

	if integrationSQLDB != nil {
		_ = integrationSQLDB.Close()
	}
	if integrationContainer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		_ = testcontainers.TerminateContainer(integrationContainer, testcontainers.StopContext(ctx))
		cancel()
	}

	os.Exit(code)
}

func newIntegrationDB(t *testing.T) *gorm.DB {
	t.Helper()

	testcontainers.SkipIfProviderIsNotHealthy(t)

	integrationDBOnce.Do(func() {
		integrationDBErr = startIntegrationDB(t)
	})
	if integrationDBErr != nil {
		t.Fatalf("start integration db: %v", integrationDBErr)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)

	resetIntegrationDB(t, ctx, integrationSQLDB)

	return integrationGormDB.Session(&gorm.Session{NewDB: true})
}

func startIntegrationDB(t *testing.T) error {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	t.Log("starting mysql testcontainer")
	container, err := tcmysql.Run(
		ctx,
		"mysql:8.4",
		tcmysql.WithDatabase("taskmanager_test"),
		tcmysql.WithUsername("root"),
		tcmysql.WithPassword("password"),
	)
	if err != nil {
		return err
	}
	t.Log("mysql testcontainer started")
	integrationContainer = container

	dsn, err := container.ConnectionString(
		ctx,
		"charset=utf8mb4",
		"parseTime=true",
		"multiStatements=true",
		"loc=UTC",
	)
	if err != nil {
		return err
	}

	sqlDB, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	integrationSQLDB = sqlDB

	if err := sqlDB.PingContext(ctx); err != nil {
		return err
	}
	t.Log("applying mysql migrations")
	applyMigrations(t, ctx, sqlDB)
	t.Log("mysql migrations applied")

	gormDB, err := gorm.Open(gormmysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return err
	}
	integrationGormDB = gormDB

	return nil
}

func applyMigrations(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()

	files, err := filepath.Glob(filepath.Join(projectRoot(t), "migrations", "mysql", "*.up.sql"))
	if err != nil {
		t.Fatalf("find migrations: %v", err)
	}
	sort.Strings(files)

	for _, file := range files {
		query, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read migration %s: %v", file, err)
		}
		if _, err := db.ExecContext(ctx, string(query)); err != nil {
			t.Fatalf("apply migration %s: %v", filepath.Base(file), err)
		}
	}
}

func resetIntegrationDB(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()

	if _, err := db.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS = 0"); err != nil {
		t.Fatalf("disable foreign key checks: %v", err)
	}

	tables := []string{
		"task_comments",
		"task_history",
		"refresh_tokens",
		"tasks",
		"team_members",
		"teams",
		"users",
	}
	for _, table := range tables {
		if _, err := db.ExecContext(ctx, "TRUNCATE TABLE "+table); err != nil {
			_, _ = db.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS = 1")
			t.Fatalf("truncate %s: %v", table, err)
		}
	}

	if _, err := db.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS = 1"); err != nil {
		t.Fatalf("enable foreign key checks: %v", err)
	}
}

func projectRoot(t *testing.T) string {
	t.Helper()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("get caller")
	}

	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}
