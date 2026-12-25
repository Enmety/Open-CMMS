package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"open-cmms/internal/config"
	"open-cmms/internal/db"
	"open-cmms/internal/httpapi"
	"open-cmms/internal/seed"
	"open-cmms/internal/store"
)

func main() {
	fileCfg := config.LoadNearExecutable()
	addr := flag.String("addr", envOr("CMMS_ADDR", ":8080"), "listen address")
	dataFlag := flag.String("data", "", "data directory for the SQLite file")
	importsFlag := flag.String("imports", "", "single Imports folder (defaults to <data>/Imports)")
	seedDemo := flag.Bool("seed-demo", envOr("CMMS_SEED_DEMO", "true") != "false", "load generic sample demo data on first run")
	secure := flag.Bool("secure-cookies", os.Getenv("CMMS_SECURE_COOKIES") == "true", "set Secure flag on session cookies (enable behind TLS)")
	flag.Parse()

	dataSet, importsSet := false, false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "data" {
			dataSet = true
		}
		if f.Name == "imports" {
			importsSet = true
		}
	})

	dataDir := config.ResolveDataDir(*dataFlag, dataSet, fileCfg)
	importsDir := config.ResolveImportsDir(*importsFlag, importsSet, dataDir, fileCfg)

	layout, err := config.EnsureImportsLayout(dataDir, importsDir)
	if err != nil {
		log.Fatal(err)
	}
	dbPath := filepath.Join(layout.DataDir, "cmms.db")
	sqlDB, err := db.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	st := store.New(sqlDB)
	if *seedDemo {
		if err := seed.EnsureDemo(st); err != nil {
			log.Fatal(err)
		}
	}

	srv := httpapi.New(st, *secure, layout.DataDir)
	srv.ImportsDir = layout.ImportsDir
	srv.EnabledLanguages = fileCfg.EnabledLanguages

	fmt.Printf("Open-CMMS %s listening on %s\n", httpapi.AppVersion, *addr)
	fmt.Printf("SQLite WAL database: %s\n", dbPath)
	fmt.Printf("Imports folder: %s\n", layout.ImportsDir)
	if *seedDemo {
		if stdoutIsTerminal() {
			fmt.Printf("Demo login (change immediately): %s / %s\n", seed.DemoAdminUser, seed.DemoAdminPass)
		} else {
			fmt.Printf("Demo login enabled (username: %s; see README for default password and change immediately)\n", seed.DemoAdminUser)
		}
	}
	log.Fatal(http.ListenAndServe(*addr, srv.Handler()))
}

func stdoutIsTerminal() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
