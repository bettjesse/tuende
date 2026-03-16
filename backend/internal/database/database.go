package database

import (
	"fmt"
	"log"

	"github.com/jessebett/tuende/internal/config"
	"github.com/jessebett/tuende/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
	dsn := cfg.GetDSN()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("✅ Connected to PostgreSQL database")
	return db, nil
}

func Migrate(db *gorm.DB) error {
	log.Println("🔄 Running database migrations...")

	// Migrate in order to handle foreign key dependencies
	// 1. Users first (no dependencies)
	if err := db.AutoMigrate(&model.User{}); err != nil {
		return fmt.Errorf("failed to migrate users: %w", err)
	}

	// 2. Events (depends on Users)
	if err := db.AutoMigrate(&model.Event{}); err != nil {
		return fmt.Errorf("failed to migrate events: %w", err)
	}

	// 3. Hangouts (depends on Users, Events)
	if err := db.AutoMigrate(&model.Hangout{}); err != nil {
		return fmt.Errorf("failed to migrate hangouts: %w", err)
	}

	// 4. RSVPs (depends on Users, Hangouts)
	if err := db.AutoMigrate(&model.RSVP{}); err != nil {
		return fmt.Errorf("failed to migrate rsvps: %w", err)
	}

	// 5. Payments (depends on Users, RSVPs)
	if err := db.AutoMigrate(&model.Payment{}); err != nil {
		return fmt.Errorf("failed to migrate payments: %w", err)
	}

	// 6. Photos (depends on Users, Hangouts)
	if err := db.AutoMigrate(&model.Photo{}); err != nil {
		return fmt.Errorf("failed to migrate photos: %w", err)
	}

	// 7. Reviews (depends on Users, Events)
	if err := db.AutoMigrate(&model.Review{}); err != nil {
		return fmt.Errorf("failed to migrate reviews: %w", err)
	}

	log.Println("✅ Database migrations completed")
	return nil
}

// CreateIndexes creates additional indexes not handled by GORM tags
func CreateIndexes(db *gorm.DB) error {
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_events_date ON events(event_date)",
		"CREATE INDEX IF NOT EXISTS idx_events_category ON events(category)",
		"CREATE INDEX IF NOT EXISTS idx_rsvps_hangout ON rsvps(hangout_id)",
		"CREATE INDEX IF NOT EXISTS idx_rsvps_user ON rsvps(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status)",
		"CREATE INDEX IF NOT EXISTS idx_payments_checkout ON payments(checkout_request_id)",
	}

	for _, idx := range indexes {
		if err := db.Exec(idx).Error; err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	log.Println("✅ Database indexes created")
	return nil
}
