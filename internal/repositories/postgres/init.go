package postgres

import (
	"fmt"
	"role-service/internal/constant"

	"role-service/internal/models"

	"github.com/arezooq/open-utils/db/connection"
	"github.com/arezooq/open-utils/db/repository"
	"github.com/arezooq/open-utils/errors"
	"github.com/arezooq/open-utils/logger"
	"gorm.io/gorm"
)

func InitPostgres() (*gorm.DB, error) {
	cfg := connection.DBConfig{
		Host:     constant.PostgresAddr,
		Port:     constant.HttpPort,
		User:     constant.PostgresUsername,
		Password: constant.PostgresPassword,
		DBName:   constant.PostgresDatabase,
		SSLMode:  constant.PostgresSSLMode,
	}

	fmt.Println("constant.HttpPort: ", constant.HttpPort)

	DB, err := connection.ConnectDB(cfg)
	if err != nil {
		return nil, errors.New("cannot connect to db: %v", err.Error(), 500)
	}

	return DB, nil
}

type RoleRepository struct {
	DB              *gorm.DB
	Roles           *repository.BasePostgresRepository[models.Role]
	Permissions     *repository.BasePostgresRepository[models.Permission]
	RolePermissions *repository.BasePostgresRepository[models.RolePermission]
	logger          *logger.Logger
}

func NewRoleRepository(gormDB *gorm.DB, log *logger.Logger) *RoleRepository {
	return &RoleRepository{
		DB:              gormDB,
		Roles:           &repository.BasePostgresRepository[models.Role]{DB: gormDB},
		Permissions:     &repository.BasePostgresRepository[models.Permission]{DB: gormDB},
		RolePermissions: &repository.BasePostgresRepository[models.RolePermission]{DB: gormDB},
		logger:          log,
	}
}
