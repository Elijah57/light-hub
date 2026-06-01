package config

import (
	"github.com/Elijah57/light-hub/internal/apperrs"
	"github.com/spf13/viper"
)

var config Config

func InitConfig() {

	viper.AddConfigPath(".")
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	var err error

	if err = viper.ReadInConfig(); err != nil {
		panic(err)
	}

	viper.Unmarshal(&config)
}

func GetMFK() (string, error) {
	mfk := GetConfig().ManufacturerKey
	if mfk == "" {
		return mfk, apperrs.ErrMfkNotSet
	}
	return mfk, nil
}

func GetConfig() Config {
	return config
}

func IsProd() bool {
	env := GetConfig().Environment

	if env == "production" || env == "prod" {
		return true
	}

	return false
}

func IsDev() bool {
	env := GetConfig().Environment

	if env == "development" || env == "dev" {
		return true
	}

	return false
}

func IsTest() bool {
	env := GetConfig().Environment

	return env == "test"
}

func Paystack() PaystackEnvs {
	paystackSecretKeyDev := GetConfig().PaystackSecretKeyDev
	paystackSecretKeyProd := GetConfig().PaystackSecretKeyProd
	paystackUri := GetConfig().PaystackUri

	if IsDev() || IsTest() {
		return PaystackEnvs{
			SecretKey: paystackSecretKeyDev,
			Uri:       paystackUri,
		}
	} else if IsProd() {
		return PaystackEnvs{
			SecretKey: paystackSecretKeyProd,
			Uri:       paystackUri,
		}
	} else {
		return PaystackEnvs{}
	}
}
