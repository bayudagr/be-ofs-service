package config

type Config struct {
	App            AppConfig      `mapstructure:"app"`
	BaseUrl        BaseUrlConfig  `mapstructure:"base_url"`
	Infrastructure Infrastructure `mapstructure:"infrastructure"`
}

type AppConfig struct {
	Name        string `mapstructure:"name"`
	ServiceName string `mapstructure:"service_name"`
	Mode        string `mapstructure:"mode"`
}

type BaseUrlConfig struct {
	Api string `mapstructure:"api"`
}

type Infrastructure struct {
	Database DatabaseConfig `mapstructure:"database"`
}

type DatabaseConfig struct {
	Portal        SqlDBConfig `mapstructure:"portal"`
	Session       SqlDBConfig `mapstructure:"session"`
	SessionFromDB bool        `mapstructure:"session_from_db"`

	MaxOpenConns    int `mapstructure:"max_open_conns"`
	MaxIdleConns    int `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int `mapstructure:"conn_max_lifetime"`
}

type SqlDBConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	DBName   string `mapstructure:"dbname"`
	User     string `mapstructure:"usr"`
	Password string `mapstructure:"pwd"`
	DBEngine string `mapstructure:"dbengine"`
}
