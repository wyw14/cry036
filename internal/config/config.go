package config

import "github.com/spf13/viper"

type Config struct {
	Port, DatabaseURL, UploadRoot string
	MaxUploadBytes                int64
}

func Load() Config {
	v := viper.New()
	v.SetEnvPrefix("APP")
	v.AutomaticEnv()
	v.SetDefault("PORT", "8080")
	v.SetDefault("UPLOAD_ROOT", "./uploads")
	v.SetDefault("MAX_UPLOAD_BYTES", int64(10<<20))
	return Config{Port: v.GetString("PORT"), DatabaseURL: v.GetString("DATABASE_URL"), UploadRoot: v.GetString("UPLOAD_ROOT"), MaxUploadBytes: v.GetInt64("MAX_UPLOAD_BYTES")}
}
