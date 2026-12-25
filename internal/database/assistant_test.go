package database

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestAssistantUpgrade(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	c, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	admin := stdlib.OpenDB(*c)
	defer admin.Close()
	schema := fmt.Sprintf("upgrade_%d", time.Now().UnixNano())
	if _, err = admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := admin.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	}()
	c.RuntimeParams["search_path"] = schema
	db := stdlib.OpenDB(*c)
	defer db.Close()
	ctx := context.Background()
	if _, err = db.Exec("CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	for version := 1; version <= 29; version++ {
		paths, err := fs.Glob(migrationFiles, fmt.Sprintf("migrations/%03d_*.sql", version))
		if err != nil || len(paths) != 1 {
			t.Fatal(version, err)
		}
		raw, err := migrationFiles.ReadFile(paths[0])
		if err != nil {
			t.Fatal(err)
		}
		if err = applyMigration(ctx, db, version, string(raw)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = db.Exec(`INSERT INTO homework(chat_id,subject,title,deadline) VALUES(5,'Go','test','2027-01-02');
 INSERT INTO homework_status(homework_id,is_completed,completed_at) VALUES(1,true,now());
 INSERT INTO calendar_events(chat_id,title,event_at,all_day) VALUES(5,'English','2027-01-03',false),(6,'Task','2027-01-04',true)`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err = Migrate(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	var all, completed, fixed, actual int
	err = db.QueryRow(`SELECT count(*),count(*) FILTER(WHERE completed),count(*) FILTER(WHERE fixed),(SELECT count(*) FROM assistant_sessions)
 FROM assistant_schedule`).Scan(&all, &completed, &fixed, &actual)
	if err != nil || all != 3 || completed != 1 || fixed != 1 || actual != 0 {
		t.Fatal(all, completed, fixed, actual, err)
	}
}
