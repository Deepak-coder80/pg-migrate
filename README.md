# pg-migrate

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-9.6+-blue.svg)](https://postgresql.org)

A simple, reliable CLI tool for migrating PostgreSQL databases between different hosts with full schema and data preservation.

## 🚀 Why pg-migrate?

### Real-World Problems It Solves

**1. Development to Production Migrations**
- Need to migrate your local development database to a staging/production server
- Complex cloud provider migrations (AWS RDS, Google Cloud SQL, Azure Database)
- Different environments with varying SSL requirements

**2. Database Cloning & Backup Restoration**
- Create exact copies of production databases for testing
- Migrate databases between different cloud providers
- Disaster recovery scenarios requiring cross-region migrations

**3. Environment Synchronization**
- Keep development, staging, and production databases in sync
- Share database snapshots with team members
- Migrate databases for CI/CD pipeline testing

**4. Cloud Migration Scenarios**
- Moving from on-premise PostgreSQL to cloud (AWS RDS, etc.)
- Switching between cloud providers
- Migrating between different database versions

### What Makes It Different

- ✅ **Cross-host migrations** - Source and destination can be on completely different servers
- ✅ **SSL support** - Works with cloud databases requiring encrypted connections
- ✅ **Safe migrations** - Schema-first approach using industry-standard pg_dump/pg_restore
- ✅ **Interactive prompts** - Guides you through the migration process
- ✅ **Hidden passwords** - Secure password input without exposure
- ✅ **Complete preservation** - Migrates schema, data, indexes, constraints, and triggers

## 📋 Prerequisites

- **PostgreSQL client tools** (`pg_dump`, `psql`)
- **Go 1.21+** (for building from source)
- **Network access** to both source and destination databases

### Installing PostgreSQL Client Tools

```bash
# Ubuntu/Debian
sudo apt update && sudo apt install postgresql-client

# macOS
brew install postgresql

# CentOS/RHEL
sudo yum install postgresql

# Windows
# Download from: https://www.postgresql.org/download/windows/
```

## 🛠 Installation

### Option 1: Download Pre-built Binary

Download the latest release for your platform from [GitHub Releases](https://github.com/Deepak-coder80/pg-migrate/releases):

```bash
# Linux/macOS
curl -L https://github.com/Deepak-coder80/pg-migrate/releases/latest/download/<which file you need> | tar xz
# or download from the build directory.
sudo mv pg-migrate /usr/local/bin/

# Or install to user directory
mv pg-migrate ~/.local/bin/
```

### Option 2: Build from Source

```bash
# Clone repository
git clone https://github.com/Deepak-coder80/pg-migrate.git
cd pg-migrate

# Build and install
make install

# Or just build for development
make dev
```

### Option 3: Docker

```bash
docker pull Deepak-coder80/pg-migrate:latest

# Create alias for easy use
alias pg-migrate='docker run --rm -it Deepak-coder80/pg-migrate:latest'
```

## 🎯 Quick Start

### Basic Migration

```bash
pg-migrate --source-db myapp_dev --source-host localhost --source-user postgres
```

This will:
1. Connect to the source database
2. Ask for passwords (hidden input)
3. Prompt for destination database name
4. Perform a complete migration

### Real-World Examples

#### 1. Development to Cloud Migration
```bash
# Migrate local dev database to AWS RDS
pg-migrate \
  --source-db myapp_dev \
  --source-host localhost \
  --source-user postgres \
  --dest-host myapp.abc123.us-east-1.rds.amazonaws.com \
  --dest-user postgres \
  --dest-ssl require
```

#### 2. Cross-Cloud Migration
```bash
# Migrate from AWS RDS to Google Cloud SQL
pg-migrate \
  --source-db production \
  --source-host aws-prod.abc123.us-east-1.rds.amazonaws.com \
  --source-user dbadmin \
  --source-ssl require \
  --dest-host gcp-prod.abc123.us-central1.sql.goog \
  --dest-user postgres \
  --dest-ssl verify-ca
```

#### 3. Database Cloning
```bash
# Clone production to staging environment
pg-migrate \
  --source-db myapp_prod \
  --source-host prod.example.com \
  --source-user readonly_user \
  --dest-host staging.example.com \
  --dest-db myapp_staging \
  --dest-user postgres
```

#### 4. Local Database Refresh
```bash
# Refresh local dev database from staging
pg-migrate \
  --source-db myapp_staging \
  --source-host staging.example.com \
  --source-user postgres \
  --dest-host localhost \
  --dest-db myapp_dev_fresh \
  --dest-user postgres \
  --dest-ssl disable
```

## 📚 Command Reference

### Required Flags
```bash
--source-db string     Source database name (required)
```

### Source Database Options
```bash
--source-host string   Source database host (default "localhost")
--source-port string   Source database port (default "5432")
--source-user string   Source database username (default "postgres")
--source-ssl string    Source SSL mode (default "require")
```

### Destination Database Options
```bash
--dest-host string     Destination database host (default "localhost")
--dest-port string     Destination database port (default "5432")
--dest-user string     Destination database username (default "postgres")
--dest-db string       Destination database name (prompted if not provided)
--dest-ssl string      Destination SSL mode (default "require")
```

### SSL Modes
- `disable` - No SSL encryption (local databases)
- `require` - Require SSL but don't verify certificate (most cloud databases)
- `verify-ca` - Require SSL and verify certificate authority
- `verify-full` - Require SSL and verify hostname

## 🔒 Security Features

### Password Protection
- Passwords are never displayed or logged
- Uses secure terminal input (golang.org/x/term)
- Passwords are not stored or cached

### SSL Support
- Full SSL/TLS encryption support
- Compatible with cloud database security requirements
- Configurable SSL verification levels

### Connection Validation
- Tests connections before starting migration
- Validates credentials and permissions
- Prevents partial migrations due to connection issues

## 🛡 Migration Safety

### What Happens During Migration

1. **Connection Validation** - Tests both source and destination connections
2. **Database Drop** - Safely drops destination database if it exists
3. **Database Creation** - Creates fresh destination database
4. **Schema Migration** - Dumps and restores complete schema using pg_dump
5. **Data Migration** - Transfers all data while preserving integrity
6. **Cleanup** - Removes temporary files

### Data Preservation
✅ **Tables and Data** - Complete data migration
✅ **Indexes** - All indexes recreated
✅ **Constraints** - Foreign keys, unique constraints, etc.
✅ **Triggers** - Custom triggers and functions
✅ **Sequences** - Auto-increment sequences with correct values
✅ **Views** - All database views
✅ **Extensions** - PostgreSQL extensions (if available on destination)

### Rollback Strategy
- Migration is atomic per the capabilities of pg_dump/pg_restore
- If migration fails, destination database is left in a clean state
- Original source database is never modified
- Temporary dump files are automatically cleaned up

## 📊 Use Cases

### 1. DevOps & CI/CD
```bash
#!/bin/bash
# Automated staging database refresh
pg-migrate \
  --source-db production \
  --source-host prod.company.com \
  --source-user $PROD_DB_USER \
  --dest-db staging \
  --dest-host staging.company.com \
  --dest-user $STAGING_DB_USER
```

### 2. Database Testing
```bash
# Create test database from production snapshot
pg-migrate \
  --source-db production \
  --source-host prod.aws.com \
  --source-user readonly \
  --dest-db test_$(date +%Y%m%d) \
  --dest-host test.local
```

### 3. Disaster Recovery
```bash
# Restore from backup server to new primary
pg-migrate \
  --source-db backup_db \
  --source-host backup.company.com \
  --source-user postgres \
  --dest-db primary_restored \
  --dest-host new-primary.company.com
```

### 4. Development Onboarding
```bash
# New developer getting production-like data
pg-migrate \
  --source-db sanitized_prod \
  --source-host dev-data.company.com \
  --source-user postgres \
  --dest-host localhost \
  --dest-db myapp_dev
```

## 🐛 Troubleshooting

### Common Issues

**1. SSL Connection Errors**
```
Error: source database ping failed: no pg_hba.conf entry
```
**Solution**: Use `--source-ssl require` for cloud databases

**2. Permission Denied**
```
Error: permission denied for database
```
**Solution**: Ensure user has CREATE/DROP database permissions

**3. pg_dump Not Found**
```
Error: pg_dump failed: executable file not found
```
**Solution**: Install PostgreSQL client tools

**4. Connection Timeout**
```
Error: connection timed out
```
**Solution**: Check network connectivity and firewall rules

### Debug Mode

Set environment variable for verbose output:
```bash
export PGDEBUG=1
pg-migrate --source-db mydb ...
```

### Log Files

Migration logs are written to stdout with timestamps:
```
2025/07/24 11:23:41 [INFO] Starting PostgreSQL database migration...
2025/07/24 11:23:51 [INFO] Source database connection successful
2025/07/24 11:23:51 [SUCCESS] Database migration completed successfully!
```

## 🏗 Development

### Building from Source

```bash
# Clone and build
git clone https://github.com/Deepak-coder80/pg-migrate.git
cd pg-migrate

# Install dependencies
make deps

# Run tests
make test

# Build for development
make dev

# Build for all platforms
make build

# Create release packages
make release
```

### Project Structure
```
pg-migrate/
├── main.go          # Main CLI application
├── go.mod           # Go module definition
├── Makefile         # Build system
├── Dockerfile       # Container build
├── README.md        # This file
└── build/           # Generated binaries
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature-name`
3. Make your changes and add tests
4. Run tests: `make test`
5. Submit a pull request

### Development Guidelines
- Follow Go best practices
- Add tests for new features
- Update documentation
- Use meaningful commit messages

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Built with [Cobra CLI](https://github.com/spf13/cobra) for command-line interface
- Uses [lib/pq](https://github.com/lib/pq) for PostgreSQL connectivity
- Relies on PostgreSQL's robust `pg_dump` and `psql` tools

## 📞 Support

- **Issues**: [GitHub Issues](https://github.com/Deepak-coder80/pg-migrate/issues)
- **Discussions**: [GitHub Discussions](https://github.com/Deepak-coder80/pg-migrate/discussions)
- **Email**: your.email@example.com

---

**Made with ❤️ for the PostgreSQL community**
