package main

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"
	_ "github.com/lib/pq"
)

func ptrIntToString(v *int) string {
	if v == nil {
		return ""
	}
	return strconv.Itoa(*v)
}

func main() {
	var (
		host        string
		port        int = 5432
		adminUser   string
		adminPass   string
		projectName string
		username    string
		password    string
		permissions []string
	)

	portStr := strconv.Itoa(port)

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("PostgreSQL Host").
				Placeholder("localhost").
				Value(&host),
			huh.NewInput().
				Title("Port").
				Placeholder("5432").
				Value(&portStr),
			huh.NewInput().
				Title("Admin User").
				Placeholder("postgres").
				Value(&adminUser),
			huh.NewInput().
				Title("Admin Password").
				Placeholder("••••••••").
				Password(true).
				Value(&adminPass),
		),
		huh.NewGroup(
			huh.NewInput().
				Title("New Database Name").
				Placeholder("project").
				Value(&projectName),
			huh.NewInput().
				Title("New Username").
				Placeholder("username").
				Value(&username),
			huh.NewInput().
				Title("New User Password").
				Placeholder("super-secret-password").
				Password(true).
				Value(&password),
		),
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Select Permissions to Grant").
				Options(
					huh.NewOption("CONNECT", "CONNECT"),
					huh.NewOption("CREATE", "CREATE"),
					huh.NewOption("TEMP", "TEMP"),
				).
				Value(&permissions),
		),
	)

	if err := form.Run(); err != nil {
		log.Fatalf("form error: %v", err)
	}

	if host == "" {
		host = "localhost"
	}
	if port == 0 {
		port = 5432
	}

	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/postgres?sslmode=disable", adminUser, adminPass, host, port)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer db.Close()

	sqlCmds := []string{
		fmt.Sprintf(`CREATE DATABASE "%s";`, projectName),
		fmt.Sprintf(`CREATE USER "%s" WITH PASSWORD '%s';`, username, password),
		fmt.Sprintf(`ALTER DATABASE "%s" OWNER TO "%s";`, projectName, username),
	}

	// Grant permissions if selected
	if len(permissions) > 0 {
		grants := strings.Join(permissions, ", ")
		sqlCmds = append(sqlCmds, fmt.Sprintf(`GRANT %s ON DATABASE "%s" TO "%s";`, grants, projectName, username))
	}

	for _, cmd := range sqlCmds {
		fmt.Println("→ Executing:", cmd)
		if _, err := db.Exec(cmd); err != nil {
			log.Fatalf("error executing %q: %v", cmd, err)
		}
	}

	fmt.Println("\nDatabase and user created successfully!")
}
