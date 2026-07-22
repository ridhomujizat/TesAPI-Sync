package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ridhomujizat/TesAPI-Sync/internal/config"
	"github.com/ridhomujizat/TesAPI-Sync/internal/database"
	"github.com/ridhomujizat/TesAPI-Sync/internal/postgres"
	"github.com/ridhomujizat/TesAPI-Sync/internal/security"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] != "create-workspace" {
		return fmt.Errorf("usage: tesapi-sync-admin create-workspace --name <name> [--expires 60m]")
	}
	flags := flag.NewFlagSet("create-workspace", flag.ContinueOnError)
	name := flags.String("name", "", "workspace name")
	expires := flags.Duration("expires", time.Hour, "owner connection URL lifetime")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	*name = strings.TrimSpace(*name)
	if len(*name) < 1 || len(*name) > 120 {
		return fmt.Errorf("workspace name must contain 1 to 120 characters")
	}
	if *expires < 5*time.Minute || *expires > 24*time.Hour {
		return fmt.Errorf("expiry must be between 5 minutes and 24 hours")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}
	token, err := security.NewToken()
	if err != nil {
		return err
	}
	hash := security.TokenHash(token)
	enrollment, err := postgres.New(pool).CreateWorkspace(ctx, *name, hash[:], time.Now().Add(*expires))
	if err != nil {
		return err
	}
	fmt.Printf("Workspace: %s (%s)\n", enrollment.Workspace.Name, enrollment.Workspace.ID)
	fmt.Printf("Owner connection URL (expires %s):\n%s/connect#enrollment=%s\n", enrollment.ExpiresAt.Format(time.RFC3339), cfg.PublicURL, token)
	return nil
}
