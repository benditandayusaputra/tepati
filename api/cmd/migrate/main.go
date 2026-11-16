package main

import (
	"context"
	"fmt"
	"os"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func main() {
	url, found := os.LookupEnv("DATABASE_URL")
	if !found || url == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL wajib diisi")
		os.Exit(1)
	}
	if err := database.Migrate(context.Background(), url); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
