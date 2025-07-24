package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// DatabaseConfig holds connection details
type DatabaseConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	Database string
	SSLMode  string
}

// Logger provides structured logging
type Logger struct {
	*log.Logger
}

func NewLogger() *Logger {
	return &Logger{
		Logger: log.New(os.Stdout, "", log.LstdFlags),
	}
}

func (l *Logger) Info(msg string) {
	l.Printf("[INFO] %s", msg)
}

func (l *Logger) Error(msg string) {
	l.Printf("[ERROR] %s", msg)
}

func (l *Logger) Success(msg string) {
	l.Printf("[SUCCESS] %s", msg)
}

func (l *Logger) Warning(msg string) {
	l.Printf("[WARNING] %s", msg)
}

var logger = NewLogger()

func main() {
	var rootCmd = &cobra.Command{
		Use:   "pg-migrate",
		Short: "PostgreSQL database migration tool",
		Long:  "A CLI tool to migrate PostgreSQL databases between different hosts",
		Run:   runMigration,
	}

	rootCmd.Flags().StringP("source-host", "s", "localhost", "Source database host")
	rootCmd.Flags().StringP("source-port", "", "5432", "Source database port")
	rootCmd.Flags().StringP("source-user", "u", "postgres", "Source database username")
	rootCmd.Flags().StringP("source-db", "d", "", "Source database name (required)")
	rootCmd.Flags().StringP("source-ssl", "", "require", "Source SSL mode (disable, require, verify-ca, verify-full)")

	rootCmd.Flags().StringP("dest-host", "", "localhost", "Destination database host")
	rootCmd.Flags().StringP("dest-port", "", "5432", "Destination database port")
	rootCmd.Flags().StringP("dest-user", "", "postgres", "Destination database username")
	rootCmd.Flags().StringP("dest-db", "", "", "Destination database name (leave empty to prompt)")
	rootCmd.Flags().StringP("dest-ssl", "", "require", "Destination SSL mode (disable, require, verify-ca, verify-full)")

	rootCmd.MarkFlagRequired("source-db")

	if err := rootCmd.Execute(); err != nil {
		logger.Error(fmt.Sprintf("Command execution failed: %v", err))
		os.Exit(1)
	}
}

func runMigration(cmd *cobra.Command, args []string) {
	logger.Info("Starting PostgreSQL database migration...")

	// Get source configuration
	sourceConfig, err := getSourceConfig(cmd)
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to get source config: %v", err))
		os.Exit(1)
	}

	// Get destination configuration
	destConfig, err := getDestConfig(cmd, sourceConfig.Database)
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to get destination config: %v", err))
		os.Exit(1)
	}

	// Validate connections
	if err := validateConnections(sourceConfig, destConfig); err != nil {
		logger.Error(fmt.Sprintf("Connection validation failed: %v", err))
		os.Exit(1)
	}

	// Perform migration
	if err := performMigration(sourceConfig, destConfig); err != nil {
		logger.Error(fmt.Sprintf("Migration failed: %v", err))
		os.Exit(1)
	}

	logger.Success("Database migration completed successfully!")
}

func getSourceConfig(cmd *cobra.Command) (*DatabaseConfig, error) {
	sourceHost, _ := cmd.Flags().GetString("source-host")
	sourcePort, _ := cmd.Flags().GetString("source-port")
	sourceUser, _ := cmd.Flags().GetString("source-user")
	sourceDB, _ := cmd.Flags().GetString("source-db")
	sourceSSL, _ := cmd.Flags().GetString("source-ssl")

	// Validate SSL mode
	if err := validateSSLMode(sourceSSL); err != nil {
		return nil, fmt.Errorf("invalid source SSL mode: %v", err)
	}

	fmt.Printf("Enter password for source database (%s@%s): ", sourceUser, sourceHost)
	sourcePassword, err := readPassword()
	if err != nil {
		return nil, fmt.Errorf("failed to read source password: %v", err)
	}

	return &DatabaseConfig{
		Host:     sourceHost,
		Port:     sourcePort,
		Username: sourceUser,
		Password: sourcePassword,
		Database: sourceDB,
		SSLMode:  sourceSSL,
	}, nil
}

func getDestConfig(cmd *cobra.Command, sourceDBName string) (*DatabaseConfig, error) {
	destHost, _ := cmd.Flags().GetString("dest-host")
	destPort, _ := cmd.Flags().GetString("dest-port")
	destUser, _ := cmd.Flags().GetString("dest-user")
	destDB, _ := cmd.Flags().GetString("dest-db")
	destSSL, _ := cmd.Flags().GetString("dest-ssl")

	// Validate SSL mode
	if err := validateSSLMode(destSSL); err != nil {
		return nil, fmt.Errorf("invalid destination SSL mode: %v", err)
	}

	fmt.Printf("Enter password for destination database (%s@%s): ", destUser, destHost)
	destPassword, err := readPassword()
	if err != nil {
		return nil, fmt.Errorf("failed to read destination password: %v", err)
	}

	// Ask for destination database name if not provided
	if destDB == "" {
		fmt.Printf("\nDestination database options:\n")
		fmt.Printf("1. Use same name as source (%s)\n", sourceDBName)
		fmt.Printf("2. Use different name\n")
		fmt.Print("Choose option (1 or 2): ")

		reader := bufio.NewReader(os.Stdin)
		choice, err := reader.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("failed to read choice: %v", err)
		}

		choice = strings.TrimSpace(choice)
		switch choice {
		case "1":
			destDB = sourceDBName
		case "2":
			fmt.Print("Enter destination database name: ")
			destDB, err = reader.ReadString('\n')
			if err != nil {
				return nil, fmt.Errorf("failed to read database name: %v", err)
			}
			destDB = strings.TrimSpace(destDB)
		default:
			return nil, fmt.Errorf("invalid choice: %s", choice)
		}
	}

	return &DatabaseConfig{
		Host:     destHost,
		Port:     destPort,
		Username: destUser,
		Password: destPassword,
		Database: destDB,
		SSLMode:  destSSL,
	}, nil
}

func validateSSLMode(sslMode string) error {
	validModes := []string{"disable", "require", "verify-ca", "verify-full"}
	for _, mode := range validModes {
		if sslMode == mode {
			return nil
		}
	}
	return fmt.Errorf("must be one of: %s", strings.Join(validModes, ", "))
}

func readPassword() (string, error) {
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return "", err
	}
	fmt.Println() // New line after password input
	return string(bytePassword), nil
}

func validateConnections(source, dest *DatabaseConfig) error {
	logger.Info("Validating database connections...")

	// Test source connection
	sourceConnStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		source.Host, source.Port, source.Username, source.Password, source.Database, source.SSLMode)

	sourceDB, err := sql.Open("postgres", sourceConnStr)
	if err != nil {
		return fmt.Errorf("failed to connect to source database: %v", err)
	}
	defer sourceDB.Close()

	if err := sourceDB.Ping(); err != nil {
		return fmt.Errorf("source database ping failed: %v", err)
	}
	logger.Info("Source database connection successful")

	// Test destination connection (connect to postgres database to check server)
	destConnStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=%s",
		dest.Host, dest.Port, dest.Username, dest.Password, dest.SSLMode)

	destDB, err := sql.Open("postgres", destConnStr)
	if err != nil {
		return fmt.Errorf("failed to connect to destination server: %v", err)
	}
	defer destDB.Close()

	if err := destDB.Ping(); err != nil {
		return fmt.Errorf("destination server ping failed: %v", err)
	}
	logger.Info("Destination server connection successful")

	return nil
}

func performMigration(source, dest *DatabaseConfig) error {
	// Step 1: Drop destination database if exists
	if err := dropDatabaseIfExists(dest); err != nil {
		return fmt.Errorf("failed to drop destination database: %v", err)
	}

	// Step 2: Create destination database
	if err := createDatabase(dest); err != nil {
		return fmt.Errorf("failed to create destination database: %v", err)
	}

	// Step 3: Dump source database
	dumpFile := fmt.Sprintf("%s_dump_%d.sql", source.Database, time.Now().Unix())
	if err := dumpDatabase(source, dumpFile); err != nil {
		return fmt.Errorf("failed to dump source database: %v", err)
	}
	defer os.Remove(dumpFile) // Clean up dump file

	// Step 4: Restore to destination database
	if err := restoreDatabase(dest, dumpFile); err != nil {
		return fmt.Errorf("failed to restore to destination database: %v", err)
	}

	return nil
}

func dropDatabaseIfExists(config *DatabaseConfig) error {
	logger.Info(fmt.Sprintf("Checking if destination database '%s' exists...", config.Database))

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=%s",
		config.Host, config.Port, config.Username, config.Password, config.SSLMode)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return err
	}
	defer db.Close()

	// Check if database exists
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)"
	err = db.QueryRow(query, config.Database).Scan(&exists)
	if err != nil {
		return err
	}

	if exists {
		logger.Warning(fmt.Sprintf("Dropping existing database '%s'", config.Database))

		// Terminate connections to the database
		terminateQuery := `
			SELECT pg_terminate_backend(pid)
			FROM pg_stat_activity
			WHERE datname = $1 AND pid <> pg_backend_pid()`

		_, err = db.Exec(terminateQuery, config.Database)
		if err != nil {
			logger.Warning(fmt.Sprintf("Could not terminate all connections: %v", err))
		}

		// Drop the database
		dropQuery := fmt.Sprintf("DROP DATABASE %s", config.Database)
		_, err = db.Exec(dropQuery)
		if err != nil {
			return err
		}
		logger.Info("Database dropped successfully")
	}

	return nil
}

func createDatabase(config *DatabaseConfig) error {
	logger.Info(fmt.Sprintf("Creating destination database '%s'...", config.Database))

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=%s",
		config.Host, config.Port, config.Username, config.Password, config.SSLMode)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return err
	}
	defer db.Close()

	createQuery := fmt.Sprintf("CREATE DATABASE %s", config.Database)
	_, err = db.Exec(createQuery)
	if err != nil {
		return err
	}

	logger.Info("Database created successfully")
	return nil
}

func dumpDatabase(config *DatabaseConfig, dumpFile string) error {
	logger.Info(fmt.Sprintf("Dumping source database '%s'...", config.Database))

	// Set environment variables for pg_dump
	os.Setenv("PGPASSWORD", config.Password)
	defer os.Unsetenv("PGPASSWORD")

	os.Setenv("PGSSLMODE", config.SSLMode)
	defer os.Unsetenv("PGSSLMODE")

	cmd := exec.Command("pg_dump",
		"-h", config.Host,
		"-p", config.Port,
		"-U", config.Username,
		"-d", config.Database,
		"-f", dumpFile,
		"--verbose",
		"--no-password")

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("pg_dump failed: %v", err)
	}

	logger.Info("Database dump completed")
	return nil
}

func restoreDatabase(config *DatabaseConfig, dumpFile string) error {
	logger.Info(fmt.Sprintf("Restoring to destination database '%s'...", config.Database))

	// Set environment variables for psql
	os.Setenv("PGPASSWORD", config.Password)
	defer os.Unsetenv("PGPASSWORD")

	os.Setenv("PGSSLMODE", config.SSLMode)
	defer os.Unsetenv("PGSSLMODE")

	cmd := exec.Command("psql",
		"-h", config.Host,
		"-p", config.Port,
		"-U", config.Username,
		"-d", config.Database,
		"-f", dumpFile,
		"--no-password")

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("psql restore failed: %v", err)
	}

	logger.Info("Database restore completed")
	return nil
}
