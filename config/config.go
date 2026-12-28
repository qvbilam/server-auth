package config

type ServerConfig struct {
	Url         string       `mapstructure:"url" json:"url"`
	Host        string       `mapstructure:"host" json:"host"`
	Name        string       `mapstructure:"name" json:"name"`
	Prefix      string       `mapstructure:"prefix" json:"prefix"`
	Port        int64        `mapstructure:"port" json:"port"`
	Product     bool         `mapstructure:"product" json:"product"`
	Tags        []string     `mapstructure:"tags" json:"tags"`
	DBConfig    *DBConfig    `mapstructure:"db" json:"db"`
	RedisConfig *RedisConfig `mapstructure:"redis" json:"redis"`
	JWTConfig   *JWTConfig   `mapstructure:"jwt" json:"jwt"`
}

type DBConfig struct {
	Host     string      `mapstructure:"host" json:"host"`
	Port     int         `mapstructure:"port" json:"port"`
	User     string      `mapstructure:"user" json:"user"`
	Password string      `mapstructure:"password" json:"password"`
	Database *DBDataBase `mapstructure:"database" json:"database"`
}

type DBDataBase struct {
	Main string `mapstructure:"main" json:"main"`
	Game string `mapstructure:"game" json:"game"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host" json:"host"`
	Port     int    `mapstructure:"port" json:"port"`
	User     string `mapstructure:"user" json:"user"`
	Password string `mapstructure:"password" json:"password"`
	Database int    `mapstructure:"database" json:"database"`
	UseTLS   bool   `mapstructure:"tls" json:"tls"`
}

type JWTConfig struct {
	Secret string `mapstructure:"secret" json:"secret"`
	Issuer string `mapstructure:"issuer" json:"issuer"`
}
