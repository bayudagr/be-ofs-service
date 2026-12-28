package config

func GetDatabaseConfig() DatabaseConfig {
	return Get().Infrastructure.Database
}
