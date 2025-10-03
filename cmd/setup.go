package cmd

import (
	"context"
	"time"

	authHttpAdaptor "github.com/thealiakbari/otp/internal/adapters/inbound/http/auth"
	userHttpAdaptor "github.com/thealiakbari/otp/internal/adapters/inbound/http/user"
	userOutboundRepo "github.com/thealiakbari/otp/internal/adapters/outbound/db/pg"
	authApp "github.com/thealiakbari/otp/internal/application/auth"
	userApp "github.com/thealiakbari/otp/internal/application/user"
	authService "github.com/thealiakbari/otp/internal/domain/auth"
	userService "github.com/thealiakbari/otp/internal/domain/user"
	authInterface "github.com/thealiakbari/otp/internal/ports/inbound/auth"
	userInterface "github.com/thealiakbari/otp/internal/ports/inbound/user"
	userRepo "github.com/thealiakbari/otp/internal/ports/outbound/user"
	"github.com/thealiakbari/otp/pkg/common/auth"
	"github.com/thealiakbari/otp/pkg/common/config"
	"github.com/thealiakbari/otp/pkg/common/db"
	"github.com/thealiakbari/otp/pkg/common/i18next"
	"github.com/thealiakbari/otp/pkg/common/logger"
	"github.com/thealiakbari/otp/pkg/common/store"
	"golang.org/x/text/language"
)

type RepositoryStorage struct {
	userRepo userRepo.UserRepository
}

type ServiceStorage struct {
	userSvc userInterface.UserService
	authSvc authInterface.AuthService
}

type ApplicationStorage struct {
	userApp userApp.UserHttpApp
	authApp authApp.AuthHttpApp
}

type HttpAdaptorStorage struct {
	UserAdaptor userHttpAdaptor.Adaptor
	AuthAdaptor authHttpAdaptor.Adaptor
}

type SetupConfig struct {
	Ctx                context.Context
	Conf               *config.AppConfig
	Logger             logger.Logger
	DB                 db.DBWrapper
	HttpAdaptorStorage HttpAdaptorStorage
}

func Setup() *SetupConfig {
	ctx := context.Background()
	conf := config.LoadConfig("./config/otp.yml")

	log, err := logger.New(
		conf.Mode,
		conf.ServiceName,
		"todoapp",
	)
	if err != nil {
		panic(err)
	}

	err = i18next.NewLanguage(language.Make(conf.Language))
	if err != nil {
		panic(err)
	}

	logInfra := log.CloneAsInfra()
	err = db.Migrate(conf.DB.Postgres, logInfra)
	if err != nil {
		logInfra.Panicf("Migration failed: %s\n", err.Error())
	}
	logInfra.Info("Migrations successfully done.")

	gormDB, err := db.NewPostgresConn(ctx, conf.DB.Postgres)
	if err != nil {
		panic(err)
	}

	dbw := db.NewDBWrapper(gormDB)

	storeInMemory := store.NewInMemoryStore()
	// run cleanup ticker for expired OTPs
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		for range ticker.C {
			storeInMemory.CleanupExpiredOTPs()
		}
	}()

	authInfra := auth.NewAuthInfra(log, conf.Core.Auth)
	repos := NewRepositoryStorage(dbw)
	services := NewServiceStorage(log, repos, storeInMemory, authInfra)

	httpApps := NewHttpAppStorage(dbw, services, log)
	httpAdaptors := NewHttpAdaptorStorage(httpApps)

	return &SetupConfig{
		Ctx:                ctx,
		Conf:               conf,
		Logger:             log,
		DB:                 dbw,
		HttpAdaptorStorage: httpAdaptors,
	}
}

func NewHttpAppStorage(
	db db.DBWrapper,
	services ServiceStorage,
	log logger.Logger,
) ApplicationStorage {
	return ApplicationStorage{
		userApp: userApp.NewUserHttpApp(services.userSvc, db),
		authApp: authApp.NewAuthHttpApp(services.authSvc, db, log),
	}
}

func NewRepositoryStorage(db db.DBWrapper) RepositoryStorage {
	return RepositoryStorage{
		userRepo: userOutboundRepo.NewUserRepository(db),
	}
}

func NewServiceStorage(log logger.Logger, repos RepositoryStorage, storeInMemory *store.InMemoryStore, authInfra auth.AuthInfra) ServiceStorage {
	userSvc := userService.NewUserService(userService.UserConfig{Logger: log, UserRepo: repos.userRepo})

	return ServiceStorage{
		userSvc: userSvc,
		authSvc: authService.NewAuthService(authService.AuthConfig{Logger: log, UserSvc: userSvc, StoreInMemory: storeInMemory, AuthInfra: authInfra}),
	}
}

func NewHttpAdaptorStorage(
	httpApps ApplicationStorage,
) HttpAdaptorStorage {
	return HttpAdaptorStorage{
		UserAdaptor: userHttpAdaptor.Adaptor{UserHttpApp: httpApps.userApp},
		AuthAdaptor: authHttpAdaptor.Adaptor{AuthHttpApp: httpApps.authApp},
	}
}
