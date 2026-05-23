package main

import (
	"database/sql"
	"testing"

	"hh_eap_simualator/config"
	"hh_eap_simualator/utils"
)

func openUsersTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE users (
		id INTEGER PRIMARY KEY,
		username TEXT NOT NULL,
		password TEXT NOT NULL,
		status TEXT NOT NULL
	)`); err != nil {
		db.Close()
		t.Fatalf("CREATE TABLE users error = %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestConfigureBootstrapAdmin(t *testing.T) {
	db := openUsersTestDB(t)
	if _, err := db.Exec("INSERT INTO users VALUES (1, 'bootstrap_admin', '', 'disabled'), (61, 'disabled_demo_user', '', 'disabled')"); err != nil {
		t.Fatalf("INSERT users error = %v", err)
	}

	err := configureBootstrapAdmin(db, config.AuthConfig{
		InitialAdminUsername: "owner",
		InitialAdminPassword: "new-admin-password",
	})
	if err != nil {
		t.Fatalf("configureBootstrapAdmin() error = %v", err)
	}

	var username, password, status string
	if err := db.QueryRow("SELECT username, password, status FROM users WHERE id = 1").Scan(&username, &password, &status); err != nil {
		t.Fatalf("SELECT admin error = %v", err)
	}
	if username != "owner" || status != "enabled" || !utils.VerifyPassword(password, "new-admin-password") {
		t.Fatalf("configured admin = username %q status %q password valid %v", username, status, utils.VerifyPassword(password, "new-admin-password"))
	}
}

func TestUpgradeLegacyDefaultPasswords(t *testing.T) {
	db := openUsersTestDB(t)
	if _, err := db.Exec("INSERT INTO users VALUES (1, 'admin', 'legacy-admin-password', 'enabled'), (61, 'PXJ158', 'legacy-demo-password', 'enabled')"); err != nil {
		t.Fatalf("INSERT users error = %v", err)
	}

	err := upgradeLegacyPasswords(db, config.AuthConfig{InitialAdminPassword: "replacement-password"})
	if err != nil {
		t.Fatalf("upgradeLegacyPasswords() error = %v", err)
	}

	var adminHash, demoHash, demoStatus string
	if err := db.QueryRow("SELECT password FROM users WHERE id = 1").Scan(&adminHash); err != nil {
		t.Fatalf("SELECT admin error = %v", err)
	}
	if err := db.QueryRow("SELECT password, status FROM users WHERE id = 61").Scan(&demoHash, &demoStatus); err != nil {
		t.Fatalf("SELECT demo user error = %v", err)
	}
	if !utils.VerifyPassword(adminHash, "replacement-password") {
		t.Fatal("default admin password was not replaced and hashed")
	}
	if !utils.VerifyPassword(demoHash, "legacy-demo-password") || demoStatus != "disabled" {
		t.Fatalf("demo user was not disabled after hash upgrade, status = %q", demoStatus)
	}
}
