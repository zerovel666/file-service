package app

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
)

type Config struct {
	AppEnv           string `env:"APP_ENV" envDefault:"local"`
	AppUrl          string `env:"APP_URL" envDefault:"localhost"`
	AppPort          int    `env:"APP_PORT" envDefault:"8000"`
	DbHost           string `env:"DB_HOST,required"`
	DbPort           int    `env:"DB_PORT" envDefault:"5432"`
	DbUser           string `env:"DB_USER,required"`
	DbPassword       string `env:"DB_PASSWORD,required"`
	DbName           string `env:"DB_NAME,required"`
	MinioUrl         string `env:"MINIO_URL,required"`
	MinioAccessKey   string `env:"MINIO_ACCESS_KEY,required"`
	MinioSecretKey   string `env:"MINIO_SECRET_KEY,required"`
	MinioBucketName  string `env:"MINIO_BUCKET_NAME,required"`
	MinioMaxFileSize string `env:"MINIO_MAX_FILE_SIZE,required"`
}

func (c *Config) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.DbUser, c.DbPassword),
		Host:     fmt.Sprintf("%s:%d", c.DbHost, c.DbPort),
		Path:     c.DbName,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}

var (
	Env    *Config
	once   sync.Once
	err_do error
)

func Load() (*Config, error) {
	once.Do(func() {
		var c Config

		//Чтение переменных из локального файла .env
		if err_do = scan(&c); err_do != nil {
			return
		}

		// Чтение переменных из окружения (PROD/QA/DEV)
		for _, variable := range os.Environ() {
			key, value, _ := strings.Cut(variable, "=")
			if err_do = bind(key, value, &c); err_do != nil {
				return
			}
		}

		if err_do = c.validate(); err_do != nil {
			return
		}
		Env = &c
	})

	return Env, err_do
}

func scan(c *Config) error {
	file, err := os.Open(".env")
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}

	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		str := strings.TrimSpace(scanner.Text())

		if str == "" || strings.HasPrefix(str, "#") {
			continue
		}

		key, value, found := strings.Cut(str, "=")
		if !found {
			continue
		}

		key = strings.TrimSpace(key)
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := bind(key, strings.TrimSpace(value), c); err != nil {
			return err
		}
	}

	return scanner.Err()
}

func bind(key, value string, c *Config) error {
	switch key {
	case "APP_ENV":
		c.AppEnv = value

	case "APP_URL":
		c.AppUrl = value

	case "APP_PORT":
		port, err := strconv.Atoi(value)
		if err != nil {
			return err
		}
		c.AppPort = port

	case "DB_HOST":
		c.DbHost = value

	case "DB_PORT":
		port, err := strconv.Atoi(value)
		if err != nil {
			return err
		}
		c.DbPort = port

	case "DB_USER":
		c.DbUser = value

	case "DB_PASSWORD":
		c.DbPassword = value

	case "DB_NAME":
		c.DbName = value

	case "MINIO_URL":
		c.MinioUrl = value

	case "MINIO_ACCESS_KEY":
		c.MinioAccessKey = value

	case "MINIO_SECRET_KEY":
		c.MinioSecretKey = value

	case "MINIO_BUCKET_NAME":
		c.MinioBucketName = value

	case "MINIO_MAX_FILE_SIZE":
		c.MinioMaxFileSize = value
	}

	return nil
}

func (c *Config) validate() error {
	t := reflect.TypeOf(c).Elem()
	v := reflect.ValueOf(c).Elem()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)
		tag := strings.Split(field.Tag.Get("env"), ",")

		for _, option := range tag[1:] {
			if option == "required" && value.IsZero() {
				return fmt.Errorf("%s is required", tag[0])
			}
		}
	}

	return nil
}
