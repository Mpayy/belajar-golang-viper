package belajar_golang_viper

import (
	"testing"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)


func TestViper(t *testing.T) {	
	var config = viper.New()
	assert.NotNil(t, config)
}

func TestJSON(t *testing.T) {
	config := viper.New()
	// config.SetConfigName("config")
	// config.SetConfigType("json")
	
	config.SetConfigFile("config.json")
	config.AddConfigPath(".")

	//membaca config
	err := config.ReadInConfig()
	assert.Nil(t, err)

	assert.Equal(t, "belajar-golang-viper", config.GetString("app.name"))
	assert.Equal(t, "1.0.0", config.GetString("app.version"))
	assert.Equal(t, "Achmad Rifaih", config.GetString("app.author"))
	assert.Equal(t, true, config.GetBool("database.show_sql"))
	assert.Equal(t, "localhost", config.GetString("database.host"))
	assert.Equal(t, 8080, config.GetInt("database.port"))
}

func TestYAML(t *testing.T) {
	config := viper.New()
	
	config.SetConfigFile("config.yaml")
	config.AddConfigPath(".")

	//membaca config
	err := config.ReadInConfig()
	assert.Nil(t, err)

	assert.Equal(t, "belajar-golang-viper", config.GetString("app.name"))
	assert.Equal(t, "1.0.0", config.GetString("app.version"))
	assert.Equal(t, "Achmad Rifaih", config.GetString("app.author"))
	assert.Equal(t, true, config.GetBool("database.show_sql"))
	assert.Equal(t, "localhost", config.GetString("database.host"))
	assert.Equal(t, 8080, config.GetInt("database.port"))
}

func TestENVFile(t *testing.T) {
	config := viper.New()
	
	config.SetConfigFile("config.env")
	config.AddConfigPath(".")

	//membaca config
	err := config.ReadInConfig()
	assert.Nil(t, err)

	assert.Equal(t, "belajar-golang-viper", config.GetString("APP_NAME"))
	assert.Equal(t, "1.0.0", config.GetString("APP_VERSION"))
	assert.Equal(t, "Achmad Rifaih", config.GetString("APP_AUTHOR"))
	assert.Equal(t, true, config.GetBool("DATABASE_SHOW_SQL"))
	assert.Equal(t, "localhost", config.GetString("DATABASE_HOST"))
	assert.Equal(t, 8080, config.GetInt("DATABASE_PORT"))
}

func TestENV(t *testing.T) {
	config := viper.New()
	
	config.SetConfigFile("config.env")
	config.AddConfigPath(".")

	//cara set env di terminal biar bisa AutomaticEnv adalah set FROM_ENV=value
	config.AutomaticEnv()

	//membaca config
	err := config.ReadInConfig()
	assert.Nil(t, err)

	assert.Equal(t, "belajar-golang-viper", config.GetString("APP_NAME"))
	assert.Equal(t, "1.0.0", config.GetString("APP_VERSION"))
	assert.Equal(t, "Achmad Rifaih", config.GetString("APP_AUTHOR"))
	assert.Equal(t, true, config.GetBool("DATABASE_SHOW_SQL"))
	assert.Equal(t, "localhost", config.GetString("DATABASE_HOST"))
	assert.Equal(t, 8080, config.GetInt("DATABASE_PORT"))

	assert.Equal(t, "Hello", config.GetString("FROM_ENV"))
}