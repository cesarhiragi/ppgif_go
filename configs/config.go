package configs

import (
	"errors"
	"os"
	"path"

	"github.com/spf13/viper"
)

var cfg *config

type config struct {
	API  APIConfig
	DB   DBConfig
	SMTP SMTPConfig
	SMS  SMSConfig
}

type APIConfig struct {
	Server     string
	UploadPath string
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Pass     string
	Database string
}

type SMTPConfig struct {
	Host string
	Port int
	User string
	Pass string
}

type SMSConfig struct {
	Url   string
	Login string
	Token string
}

func init() {
	viper.SetDefault("api.server", "localhost:8000")
	viper.SetDefault("api.upload_path", "static/uploads")
	viper.SetDefault("api.upload_web", "uploads")

	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", "5432")
	viper.SetDefault("database.name", "postgres")
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.pass", "")

	viper.SetDefault("smtp.host", "localhost")
	viper.SetDefault("smtp.port", "465")
	viper.SetDefault("smtp.user", "localhost@localhost.com")
	viper.SetDefault("smtp.pass", "")

	viper.SetDefault("sms.url", "localhost")
	viper.SetDefault("sms.login", "user")
	viper.SetDefault("sms.token", "")
}

func Load() error {
	e, err := os.Executable()
	if err != nil {
		return errors.New("ERRO AO PEGAR O PATH DO EXECUTAVEL")
	}

	viper.SetConfigName("env")
	viper.SetConfigType("toml")
	viper.AddConfigPath(path.Dir(e))
	err = viper.ReadInConfig()
	if err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return err
		}
	}

	cfg = new(config)

	cfg.API = APIConfig{
		Server:     viper.GetString("api.server"),
		UploadPath: viper.GetString("api.upload_path"),
	}

	cfg.DB = DBConfig{
		Host:     viper.GetString("database.host"),
		Port:     viper.GetString("database.port"),
		User:     viper.GetString("database.user"),
		Pass:     viper.GetString("database.pass"),
		Database: viper.GetString("database.database"),
	}

	cfg.SMTP = SMTPConfig{
		Host: viper.GetString("smtp.host"),
		Port: viper.GetInt("smtp.port"),
		User: viper.GetString("smtp.user"),
		Pass: viper.GetString("smtp.pass"),
	}

	cfg.SMS = SMSConfig{
		Url:   viper.GetString("sms.url"),
		Login: viper.GetString("sms.login"),
		Token: viper.GetString("sms.token"),
	}

	return nil
}

func GetDB() DBConfig {
	return cfg.DB
}

func GetAPI() APIConfig {
	return cfg.API
}

func GetUploadPath() string {
	return cfg.API.UploadPath
}

func GetSMTP() SMTPConfig {
	return cfg.SMTP
}

func GetSMS() SMSConfig {
	return cfg.SMS
}
