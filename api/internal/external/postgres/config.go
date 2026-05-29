package postgres

type PostgresConfig struct {
	Host     string `env:"POSTGRES_HOST" env-default:"localhost"`
	Port     string `env:"POSTGRES_PORT" env-default:"5432"`
	User     string `env:"POSTGRES_USER" env-default:"user1"`
	Name     string `env:"POSTGRES_DB" env-default:"database1"`
	Password string `env:"POSTGRES_PASSWORD" env-default:"123"`
}
