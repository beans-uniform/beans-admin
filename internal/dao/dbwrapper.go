package dao

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"beans/admin/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	internal_logger "beans/admin/internal/logger"
)

type DbWrapper struct {
	*gorm.DB
	cancel    context.CancelFunc
	closeOnce sync.Once
}

func (dao *DbWrapper) GetDB() *gorm.DB {
	return dao.DB
}

func (d *DbWrapper) Close() error {
	var err error
	d.closeOnce.Do(func() {
		// stop health check routine
		if d.cancel != nil {
			d.cancel()
		}

		// close database connection
		sqlDB, sqlErr := d.DB.DB()
		if sqlErr != nil {
			err = sqlErr
			return
		}
		err = sqlDB.Close()
	})
	return err
}

func (d *DbWrapper) WithContext(ctx context.Context) *gorm.DB {
	return d.DB.WithContext(ctx)
}

func (d *DbWrapper) Transaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return d.DB.Transaction(func(tx *gorm.DB) error {
		return fn(tx.WithContext(ctx))
	})
}

func (d *DbWrapper) startHealthCheck(ctx context.Context, period time.Duration) {
	// create a new context for health check
	ctx, cancel := context.WithCancel(ctx)
	d.cancel = cancel

	go func() {
		log := internal_logger.FromContext(ctx)
		ticker := time.NewTicker(period)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Info("Health check routine stopped")
				return
			case <-ticker.C:
				if err := checkDBHealth(d.DB); err != nil {
					log.Errorw("Database health check failed",
						"error", err,
					)
				}

				// monitor connection pool status
				if stats, err := getConnectionStats(d.DB); err == nil {
					log.Infow("Database connection pool stats",
						"max_open_conns", stats.MaxOpenConnections,
						"open_conns", stats.OpenConnections,
						"in_use", stats.InUse,
						"idle", stats.Idle,
						"wait_count", stats.WaitCount,
						"wait_duration", stats.WaitDuration,
						"max_idle_closed", stats.MaxIdleClosed,
						"max_lifetime_closed", stats.MaxLifetimeClosed,
					)
				}
			}
		}
	}()
}

// NewMySQL creates a new MySQL connection using GORM
func New(ctx context.Context, cfg *config.DatabaseConfig) (*DbWrapper, error) {
	log := internal_logger.FromContext(ctx)

	// Enable GORM logger with detailed configuration
	gormLogger := logger.New(
		NewGormLogWriter(ctx, log),
		logger.Config{
			SlowThreshold:             time.Second,       // Slow SQL threshold
			LogLevel:                  getGormLogLevel(), // Log level: Silent, Error, Warn, Info
			IgnoreRecordNotFoundError: true,              // Ignore ErrRecordNotFound error for logger
			Colorful:                  false,             // Disable color
		},
	)

	var dbWrapper *DbWrapper
	var db *gorm.DB
	// Open connection with retry
	var err error
	for i := 0; i < cfg.MaxRetries; i++ {
		db, err = connectDBWithLogger(cfg, gormLogger)
		if err == nil {
			break
		}

		if i < cfg.MaxRetries-1 {
			log.Warnw("Failed to connect to MySQL, retrying...",
				"error", err,
				"attempt", i+1,
				"max_attempts", cfg.MaxRetries,
			)
			time.Sleep(cfg.RetryInterval)
		}
	}

	if err != nil {
		log.Errorw("All attempts to connect to MySQL failed",
			"error", err,
			"max_attempts", cfg.MaxRetries,
		)
		return nil, fmt.Errorf("connect to mysql: %w", err)
	}

	// Get underlying SQL DB
	sqlDB, err := db.DB()
	if err != nil {
		log.Errorw("Failed to get underlying SQL DB", "error", err)
		return nil, fmt.Errorf("get sql db: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	dbWrapper = &DbWrapper{DB: db}
	dbWrapper.startHealthCheck(ctx, cfg.HealthCheckPeriod)

	// Auto migrate models
	// if err := autoMigrate(db); err != nil {
	// 	log.Errorw("Failed to auto migrate models", "error", err)
	// 	return nil, fmt.Errorf("auto migrate: %w", err)
	// }

	log.Info("Successfully connected to MySQL")
	return dbWrapper, nil
}

func connectDBWithLogger(cfg *config.DatabaseConfig, gormLogger logger.Interface) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable TimeZone=%s",
		cfg.Host, cfg.Port, cfg.UserName, cfg.Password, cfg.Database, cfg.Timezone)

	return gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
}

func checkDBHealth(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get sql.DB: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	return sqlDB.PingContext(ctx)
}

func getConnectionStats(db *gorm.DB) (*sql.DBStats, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	stats := sqlDB.Stats()
	return &stats, nil
}
