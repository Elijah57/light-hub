package config

type Config struct {
	Environment               string `mapstructure:"ENVIRONMENT"`
	ProjectName               string `mapstructure:"PROJECT_NAME"`
	Port                      string `mapstructure:"APP_PORT"`
	NodeId                    string `mapstructure:"NODE_ID"`
	SecretKey                 string `mapstructure:"SECRET_KEY"`
	PIIEncryptKey             string `mapstructure:"PII_ENCRYPT_KEY"`
	CookieExpiry              int    `mapstructure:"COOKIE_EXPIRY"`
	DriverTokenExpiry         int    `mapstructure:"DRIVER_TOKEN_EXPIRY"`
	EmailOtpExpireSeconds     int64  `mapstructure:"EMAIL_OTP_EXPIRE_SECONDS"`
	AccessTokenExpireMinutes  int    `mapstructure:"ACCESS_TOKEN_EXPIRE_MINUTES"`
	RefreshTokenExpireMinutes int    `mapstructure:"REFRESH_TOKEN_EXPIRE_MINUTES"`
	PostgresUser              string `mapstructure:"POSTGRES_USER"`
	PostgresPassword          string `mapstructure:"POSTGRES_PASSWORD"`
	PostgresServer            string `mapstructure:"POSTGRES_SERVER"`
	PostgresPort              string `mapstructure:"POSTGRES_PORT"`
	PostgresDB                string `mapstructure:"POSTGRES_DB"`
	PostgresDBTest            string `mapstructure:"POSTGRES_DB_TEST"`
	MongoUri                  string `mapstructure:"MONGO_URI"`
	MailSenderEmail           string `mapstructure:"MAIL_SENDER_EMAIL"`
	MailSenderApiKey          string `mapstructure:"MAIL_SENDER_API_KEY"`
	MailSenderPassword        string `mapstructure:"MAIL_SENDER_PASS"`
	MailSenderHost            string `mapstructure:"MAIL_SENDER_HOST"`
	MailSenderPort            int    `mapstructure:"MAIL_SENDER_PORT"`
	RedisUrl                  string `mapstructure:"REDIS_URL"`
	PaystackSecretKeyDev      string `mapstructure:"PAYSTACK_SECRET_KEY_DEV"`
	PaystackSecretKeyProd     string `mapstructure:"PAYSTACK_SECRET_KEY_PROD"`
	PaystackUri               string `mapstructure:"PAYSTACK_URI"`
	Domain                    string `mapstructure:"DOMAIN"`
	UploadToken               string `mapstructure:"UPLOAD_TOKEN"`

	ManufacturerKey string `mapstructure:"MANUFACTURER_KEY"`

	SmsApiKey          string `mapstructure:"SMS_API_KEY"`
	SmsSenderID        string `mapstructure:"SMS_SENDER_ID"`
	SpacesAccessKey    string `mapstructure:"SPACES_KEY"`
	SpacesSecret       string `mapstructure:"SPACES_SECRET"`
	SpacesRegion       string `mapstructure:"SPACES_REGION"`
	SpacesEndpoint     string `mapstructure:"SPACES_ENDPOINT"`
	SpacesBucket       string `mapstructure:"SPACES_BUCKET"`
	IdentityPassApiKey string `mapstructure:"IDENTITYPASS_APIKEY"`
	IdentityPassAppId  string `mapstructure:"IDENTITYPASS_APPID"`
	IdentityPassUrl    string `mapstructure:"IDENTITYPASS_URL"`
	DikriptApiKey      string `mapstructure:"DIKRIPT_APIKEY"`
	DikriptUrl         string `mapstructure:"DIKRIPT_BASEURL"`

	SmtpPass string `mapstructure:"SMTP_PASS"`
	SmtpUser string `mapstructure:"SMTP_USER"`

	// Email

	PostmarkUrl       string `mapstructure:"POSTMARK_URL"`
	PostmarkApiKey    string `mapstructure:"POSTMARK_API_KEY"`
	PostmarkEmailUser string `mapstructure:"POSTMARK_EMAIL_USER"`

	//

	DeliveryChargePerKm          float64 `mapstructure:"DELIVERY_PER_KM"`
	DeliveryChargeDurationPerMin float64 `mapstructure:"DELIVERY_PER_MIN"`
	PlatformFeePercent           float64 `mapstructure:"PLATFORM_FEE_PERCENT"`
	VATPercent                   float64 `mapstructure:"VAT_PERCENT"`
	// PostmarkEmailUser         			 string 	`mapstructure:"POSTMARK_EMAIL_USER"`
}

type PaystackEnvs struct {
	SecretKey string
	Uri       string
}

type JWTConfig struct {
	Secret string `mapstructure:"JWT_SECRET"`
	Expiry int    `mapstructure:"JWT_EXPIRY"`
}
