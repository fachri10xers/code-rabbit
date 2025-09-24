package datalayer

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/fachri10xers/code-rabbit/config"
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	glog "gorm.io/gorm/logger"
)

var DB *gorm.DB

func GetDB() *gorm.DB {
	return DB
}

func InitDB(logger *logrus.Logger) {
	var err error
	dsn := fmt.Sprintf(
		"host='%s' port=%d user='%s' dbname='%s' password='%s'",
		config.Get().DB.Host,
		config.Get().DB.Port,
		config.Get().DB.User,
		config.Get().DB.Schema,
		config.Get().DB.Password,
	)

	logLevel := glog.Warn
	if config.Get().DB.Debug {
		logLevel = glog.Info
	}

	gormLogger := glog.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		glog.Config{
			SlowThreshold:             time.Second, // Slow SQL threshold
			LogLevel:                  logLevel,    // Log level
			IgnoreRecordNotFoundError: true,        // Ignore ErrRecordNotFound error for logger
			Colorful:                  true,
		},
	)

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: gormLogger})
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	sqlDB, _ := DB.DB()
	sqlDB.SetMaxIdleConns(config.Get().DB.MaxIdealConnections)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}

	if config.Get().DB.MigrateSchema {
		tables := []interface{}{
			&models.Auth{},
			&models.EmailAuth{},
			&models.OTP{},
			&models.FirebaseAuth{},
			&models.ShopifyAuth{},
			&models.WebhookLog{},
		}
		for _, table := range tables {
			if err := DB.AutoMigrate(table); err != nil {
				logger.WithContext(context.Background()).Fatalf("Error: %v\n", err)
			}
		}
	}
}
