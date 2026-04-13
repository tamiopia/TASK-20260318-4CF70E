package config

import "os"

type Config struct {
	AppEnv            string
	AppPort           string
	MySQLHost         string
	MySQLPort         string
	MySQLDatabase     string
	MySQLUser         string
	MySQLPassword     string
	StorageRoot       string
	FrontendDist      string
	SessionTTLHours   string
	MigrationsDir     string
	SeedAdminUsername string
	SeedAdminPassword string
	SeedAdminName     string
}

func Load() Config {
	return Config{
		AppEnv:            getenv("APP_ENV", "development"),
		AppPort:           getenv("APP_PORT", "8080"),
		MySQLHost:         getenv("MYSQL_HOST", "mysql"),
		MySQLPort:         getenv("MYSQL_PORT", "3306"),
		MySQLDatabase:     getenv("MYSQL_DATABASE", "pharma_platform"),
		MySQLUser:         getenv("MYSQL_USER", "platform_user"),
		MySQLPassword:     getenv("MYSQL_PASSWORD", "platform_pass"),
		StorageRoot:       getenv("STORAGE_ROOT", "/data"),
		FrontendDist:      getenv("FRONTEND_DIST", "./web"),
		SessionTTLHours:   getenv("SESSION_TTL_HOURS", "8"),
		MigrationsDir:     getenv("MIGRATIONS_DIR", "./migrations"),
		SeedAdminUsername: getenv("SEED_ADMIN_USERNAME", "admin"),
		SeedAdminPassword: getenv("SEED_ADMIN_PASSWORD", "admin1234"),
		SeedAdminName:     getenv("SEED_ADMIN_NAME", "System Administrator"),
	}
}

func (c Config) Address() string {
	return ":" + c.AppPort
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
