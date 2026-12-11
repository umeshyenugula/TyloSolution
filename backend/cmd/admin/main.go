package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/tylosolution/platform/internal/audit"
	"github.com/tylosolution/platform/internal/auth"
	"github.com/tylosolution/platform/internal/config"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/email"
	"github.com/tylosolution/platform/internal/logger"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}
	if cfg.DatabaseURL == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL must be set to run admin bootstrap or migrations")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := database.ConnectPool(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "database error: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	switch os.Args[1] {
	case "migrate":
		if err := database.RunMigrations(ctx, pool); err != nil {
			fmt.Fprintf(os.Stderr, "migration failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Migrations applied successfully.")
	case "admin":
		if len(os.Args) < 3 || os.Args[2] != "create" {
			printUsage()
			os.Exit(1)
		}
		fs := flag.NewFlagSet("admin create", flag.ExitOnError)
		emailFlag := fs.String("email", "", "Administrator email address")
		nameFlag := fs.String("name", "", "Administrator full name")
		desigFlag := fs.String("designation", "Platform Administrator", "Designation")
		pwdFlag := fs.String("password", "", "Strong initial password (or set ADMIN_BOOTSTRAP_PASSWORD)")
		_ = fs.Parse(os.Args[3:])

		password := *pwdFlag
		if password == "" {
			password = os.Getenv("ADMIN_BOOTSTRAP_PASSWORD")
		}
		if *emailFlag == "" || *nameFlag == "" || password == "" {
			fmt.Fprintln(os.Stderr, "Usage: tylosolution admin create --email <email> --name <name> --password <strong-password>")
			os.Exit(1)
		}

		if err := database.RunMigrations(ctx, pool); err != nil {
			fmt.Fprintf(os.Stderr, "migration failed: %v\n", err)
			os.Exit(1)
		}

		log := logger.New(cfg.AppEnv)
		store := database.NewPgStore(pool)
		authSvc := auth.NewService(store, cfg, email.NewAdapter(cfg, log), audit.NewService(store))
		user, err := authSvc.CreateAdmin(ctx, "", *emailFlag, *nameFlag, *desigFlag, password)
		if err != nil {
			fmt.Fprintf(os.Stderr, "admin creation failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Administrator created successfully.\nID: %s\nEmail: %s\nRole: %s\n", user.ID, user.Email, user.Role)
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("TyloSolution Administrative CLI")
	fmt.Println("Commands:")
	fmt.Println("  migrate")
	fmt.Println("  admin create --email <email> --name <full_name> --password <strong_password> [--designation <title>]")
}
