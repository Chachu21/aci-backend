package database

import (
	"fmt"
	"log"

	"github.com/Twin-Byte-Solution/employeelist-backend/internal/config"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/models"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB(cfg *config.Config) error {
	var dsn string
	
	// Use DATABASE_URL if provided (e.g., from Render, Heroku, etc.)
	// Otherwise, build DSN from individual components
	if cfg.DatabaseURL != "" {
		dsn = cfg.DatabaseURL
		log.Println("Using DATABASE_URL for connection")
	} else {
		// Validate that all individual components are provided
		if cfg.DBHost == "" || cfg.DBPort == "" || cfg.DBUser == "" || cfg.DBPassword == "" || cfg.DBName == "" {
			return fmt.Errorf("database configuration incomplete: either DATABASE_URL or all of DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME must be provided")
		}
		dsn = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
			cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.DBSSLMode)
		log.Println("Using individual database components for connection")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %v", err)
	}

	DB = db

    // Optional destructive reset when DB_RESET=true
    if cfg.DBReset {
        log.Println("DB_RESET is true: dropping and recreating all tables...")
        // Safer hard reset for Postgres: drop and recreate schema in non-production
        if cfg.Environment != "production" {
            if err := DB.Exec("DROP SCHEMA public CASCADE;").Error; err != nil {
                log.Printf("Failed to drop schema: %v - falling back to table drops", err)
                // Fallback to targeted drops
                _ = DB.Migrator().DropTable(&models.UserDepartment{})
                _ = DB.Migrator().DropTable(&models.PasswordResetToken{})
                _ = DB.Migrator().DropTable(&models.Department{})
                _ = DB.Migrator().DropTable(&models.User{})
            } else {
                if err := DB.Exec("CREATE SCHEMA public;").Error; err != nil {
                    return fmt.Errorf("failed to recreate schema: %v", err)
                }
            }
        } else {
            // Never drop entire schema in production; only drop known tables
            _ = DB.Migrator().DropTable(&models.UserDepartment{})
            _ = DB.Migrator().DropTable(&models.PasswordResetToken{})
            _ = DB.Migrator().DropTable(&models.Department{})
            _ = DB.Migrator().DropTable(&models.User{})
        }

        if err := DB.AutoMigrate(&models.User{}, &models.Department{}, &models.UserDepartment{}, &models.PasswordResetToken{}); err != nil {
            return fmt.Errorf("failed to re-migrate database: %v", err)
        }
        // Seed admin user after reset
        seedAdminUser(cfg)
        log.Println("Database reset, migrated, and seeded successfully")
        return nil
    }

	// Check if users and departments tables exist
    var usersCount int64
    var departmentsCount int64
    var userDepartmentsCount int64
    var passwordResetTokensCount int64
	DB.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema = CURRENT_SCHEMA() AND table_name = 'users'").Scan(&usersCount)
	DB.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema = CURRENT_SCHEMA() AND table_name = 'departments'").Scan(&departmentsCount)
    DB.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema = CURRENT_SCHEMA() AND table_name = 'user_departments'").Scan(&userDepartmentsCount)
    DB.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema = CURRENT_SCHEMA() AND table_name = 'password_reset_tokens'").Scan(&passwordResetTokensCount)

	if usersCount == 0 {
		if err := DB.AutoMigrate(&models.User{}); err != nil {
			return fmt.Errorf("failed to migrate users table: %v", err)
		}
		log.Println("Users table created successfully")
	} else {
		// Run AutoMigrate even if table exists to add new columns (like google_id, microsoft_id)
		if err := DB.AutoMigrate(&models.User{}); err != nil {
			return fmt.Errorf("failed to migrate users table schema: %v", err)
		}
		log.Println("Users table already exists, schema updated if needed")
	}

	if departmentsCount == 0 {
		if err := DB.AutoMigrate(&models.Department{}); err != nil {
			return fmt.Errorf("failed to migrate departments table: %v", err)
		}
		log.Println("Departments table created successfully")
	} else {
		log.Println("Departments table already exists, skipping departments migration")
	}

    if userDepartmentsCount == 0 {
        if err := DB.AutoMigrate(&models.UserDepartment{}); err != nil {
            return fmt.Errorf("failed to migrate user_departments table: %v", err)
        }
        log.Println("UserDepartments table created successfully")
    } else {
        log.Println("UserDepartments table already exists, skipping user_departments migration")
    }

    if passwordResetTokensCount == 0 {
        if err := DB.AutoMigrate(&models.PasswordResetToken{}); err != nil {
            return fmt.Errorf("failed to migrate password_reset_tokens table: %v", err)
        }
        log.Println("PasswordResetTokens table created successfully")
    } else {
        log.Println("PasswordResetTokens table already exists, skipping password_reset_tokens migration")
    }

	// Seed admin user
	seedAdminUser(cfg)

	log.Println("Database initialized successfully")
	return nil
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func seedAdminUser(cfg *config.Config) {
	var user models.User
	result := DB.Where("email = ?", cfg.AdminUsername).First(&user)
	if result.Error != nil {
		hashedPassword, err := hashPassword(cfg.AdminPassword)
		if err != nil {
			log.Printf("Failed to hash password: %v", err)
			return
		}
		adminUser := models.User{
			ID:        uuid.New(),
			FirstName: "Admin",
			LastName:  "User",
			Email:     cfg.AdminUsername,
			Password:  string(hashedPassword),
			Status:    true,
			Role:      "admin",
		}
		if err := DB.Create(&adminUser).Error; err != nil {
			log.Printf("Failed to create admin user: %v", err)
		} else {
			log.Println("Default admin user created:", cfg.AdminUsername)
		}
	} else {
		log.Println("Admin user already exists:", cfg.AdminUsername)
	}
}
