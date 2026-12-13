package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime configuration for the API server.
type Config struct {
	Env                        string
	Port                       string
	DatabaseURL                string
	JWTSecret                  string
	AccessTokenTTL             time.Duration
	RefreshTokenTTL            time.Duration
	ResetTokenTTL              time.Duration
	RegistrationOTPTTL         time.Duration
	RegistrationOTPMaxAttempts int
	MailerDriver               string
	SMTPHost                   string
	SMTPPort                   int
	SMTPUsername               string
	SMTPPassword               string
	SMTPFrom                   string
	CORSOrigins                []string
	CookieSecure               bool
}

// Load reads configuration from environment variables with sensible defaults for local development.
func Load() (Config, error) {
	env := getEnv("APP_ENV", "development")

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		// Support reading Postgres password from Docker secret file if DATABASE_URL isn't passed directly.
		dbHost := getEnv("DB_HOST", "")
		if dbHost != "" {
			dbPort := getEnv("DB_PORT", "5432")
			dbUser := getEnv("DB_USER", "postgres")
			dbName := getEnv("DB_NAME", "serviceops")
			dbPass := os.Getenv("DB_PASSWORD")
			if dbPass == "" {
				if passFile := os.Getenv("DB_PASSWORD_FILE"); passFile != "" {
					raw, err := os.ReadFile(passFile)
					if err != nil {
						return Config{}, fmt.Errorf("read DB_PASSWORD_FILE: %w", err)
					}
					dbPass = strings.TrimSpace(string(raw))
				}
			}
			dbSSL := getEnv("DB_SSLMODE", "disable")
			dbURL = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", dbUser, dbPass, dbHost, dbPort, dbName, dbSSL)
		}
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		if env == "production" {
			return Config{}, fmt.Errorf("JWT_SECRET is required in production")
		}
		jwtSecret = "dev-insecure-jwt-secret-change-me"
	}

	accessTTL, err := getDurationEnv("ACCESS_TOKEN_TTL", 15*time.Minute)
	if err != nil {
		return Config{}, err
	}
	refreshTTL, err := getDurationEnv("REFRESH_TOKEN_TTL", 7*24*time.Hour)
	if err != nil {
		return Config{}, err
	}
	resetTTL, err := getDurationEnv("RESET_TOKEN_TTL", time.Hour)
	if err != nil {
		return Config{}, err
	}
	registrationOTPTTL, err := getDurationEnv("REGISTRATION_OTP_TTL", 10*time.Minute)
	if err != nil {
		return Config{}, err
	}
	registrationOTPMaxAttempts, err := getIntEnv("REGISTRATION_OTP_MAX_ATTEMPTS", 5)
	if err != nil {
		return Config{}, err
	}
	if registrationOTPMaxAttempts < 1 || registrationOTPMaxAttempts > 20 {
		return Config{}, fmt.Errorf("REGISTRATION_OTP_MAX_ATTEMPTS must be between 1 and 20")
	}

	smtpUsername := getEnv("SMTP_USERNAME", os.Getenv("GMAIL_ADDRESS"))
	smtpPassword := getEnv("SMTP_PASSWORD", os.Getenv("GMAIL_APP_PASSWORD"))
	mailerDriver := strings.ToLower(getEnv("MAILER_DRIVER", ""))
	if mailerDriver == "" {
		if smtpUsername != "" && smtpPassword != "" {
			mailerDriver = "smtp"
		} else {
			mailerDriver = "log"
		}
	}
	if mailerDriver != "smtp" && mailerDriver != "log" {
		return Config{}, fmt.Errorf("MAILER_DRIVER must be smtp or log")
	}
	smtpPort, err := getIntEnv("SMTP_PORT", 587)
	if err != nil {
		return Config{}, err
	}
	if smtpPort < 1 || smtpPort > 65535 {
		return Config{}, fmt.Errorf("SMTP_PORT must be between 1 and 65535")
	}
	smtpHost := getEnv("SMTP_HOST", "smtp.gmail.com")
	smtpFrom := getEnv("SMTP_FROM", smtpUsername)
	if mailerDriver == "smtp" && (smtpHost == "" || smtpUsername == "" || smtpPassword == "" || smtpFrom == "") {
		return Config{}, fmt.Errorf("SMTP_HOST, SMTP_USERNAME, SMTP_PASSWORD, and SMTP_FROM are required when MAILER_DRIVER=smtp")
	}
	if env == "production" && mailerDriver != "smtp" {
		return Config{}, fmt.Errorf("MAILER_DRIVER=smtp is required in production for registration verification")
	}

	corsRaw := getEnv("CORS_ORIGINS", "http://localhost:5173,http://localhost:3000")
	var corsOrigins []string
	for _, o := range strings.Split(corsRaw, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			corsOrigins = append(corsOrigins, trimmed)
		}
	}

	cookieSecure, err := getBoolEnv("COOKIE_SECURE", env == "production")
	if err != nil {
		return Config{}, err
	}

	return Config{
		Env:                        env,
		Port:                       getEnv("PORT", "8080"),
		DatabaseURL:                dbURL,
		JWTSecret:                  jwtSecret,
		AccessTokenTTL:             accessTTL,
		RefreshTokenTTL:            refreshTTL,
		ResetTokenTTL:              resetTTL,
		RegistrationOTPTTL:         registrationOTPTTL,
		RegistrationOTPMaxAttempts: registrationOTPMaxAttempts,
		MailerDriver:               mailerDriver,
		SMTPHost:                   smtpHost,
		SMTPPort:                   smtpPort,
		SMTPUsername:               smtpUsername,
		SMTPPassword:               smtpPassword,
		SMTPFrom:                   smtpFrom,
		CORSOrigins:                corsOrigins,
		CookieSecure:               cookieSecure,
	}, nil
}

func getIntEnv(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	result, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid integer for %s: %w", key, err)
	}
	return result, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("invalid duration for %s: %w", key, err)
	}
	return d, nil
}

func getBoolEnv(key string, fallback bool) (bool, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("invalid boolean for %s: %w", key, err)
	}
	return b, nil
}
