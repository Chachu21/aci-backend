package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Twin-Byte-Solution/employeelist-backend/internal/config"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/models"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/repositories"
	"github.com/Twin-Byte-Solution/employeelist-backend/pkg/auth"
	"github.com/Twin-Byte-Solution/employeelist-backend/pkg/email"
	"github.com/Twin-Byte-Solution/employeelist-backend/pkg/oauth"
	"github.com/google/uuid"
)

type UserServiceInterface interface {
	GetAllUsers() ([]models.User, error)
	GetAllUsersPaginated(page, limit int) (*models.PaginatedUsersResponse, error)
	GetAllUsersPaginatedWithSort(page, limit int, sortField, sortOrder string) (*models.PaginatedUsersResponse, error)
	GetUserByID(id uuid.UUID) (*models.User, error)
	GetUsersByRole(role string) ([]models.User, error)
	GetUsersByRolePaginated(role string, page, limit int) (*models.PaginatedUsersResponse, error)
	SearchUsers(query string, page, limit int) (*models.PaginatedUsersResponse, error)
	CreateUser(req *models.CreateUserRequest) (*models.User, error)
	UpdateUser(id uuid.UUID, req *models.UpdateUserRequest) (*models.User, error)
	UpdateUserStatus(id uuid.UUID, status bool) error
	ChangePassword(id uuid.UUID, req *models.ChangePasswordRequest) error
	ResetPassword(id uuid.UUID, req *models.ResetPasswordRequest) error
	ForgotPassword(req *models.ForgotPasswordRequest) error
	ValidateResetToken(token string) error
	GetResetTokenDetails(token string) (*models.PasswordResetToken, error)
	ResetPasswordWithToken(req *models.ResetPasswordWithTokenRequest) (*models.AuthResponse, error)
	DeleteUser(id uuid.UUID) error
	Login(req *models.LoginRequest) (*models.AuthResponse, error)
	OAuthLogin(req *models.OAuthLoginRequest) (*models.AuthResponse, error)
	RefreshToken(refreshToken string) (*models.AuthResponse, error)
}

type userService struct {
	userRepo      repositories.UserRepository
	tokenRepo     repositories.PasswordResetTokenRepository
	emailService  email.EmailService
	cfg           *config.Config
}

func NewUserService(userRepo repositories.UserRepository, tokenRepo repositories.PasswordResetTokenRepository, emailService email.EmailService, cfg *config.Config) UserServiceInterface {
	return &userService{
		userRepo:     userRepo,
		tokenRepo:    tokenRepo,
		emailService: emailService,
		cfg:          cfg,
	}
}

func (s *userService) GetAllUsers() ([]models.User, error) {
	return s.userRepo.GetAll()
}

func (s *userService) GetAllUsersPaginated(page, limit int) (*models.PaginatedUsersResponse, error) {
	users, total, err := s.userRepo.GetAllPaginated(page, limit)
	if err != nil {
		return nil, err
	}

	totalPages := (total + limit - 1) / limit // Ceiling division

	return &models.PaginatedUsersResponse{
		Data: users,
		Pagination: models.PaginationInfo{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *userService) GetAllUsersPaginatedWithSort(page, limit int, sortField, sortOrder string) (*models.PaginatedUsersResponse, error) {
	users, total, err := s.userRepo.GetAllPaginatedWithSort(page, limit, sortField, sortOrder)
	if err != nil {
		return nil, err
	}

	totalPages := (total + limit - 1) / limit // Ceiling division

	return &models.PaginatedUsersResponse{
		Data: users,
		Pagination: models.PaginationInfo{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *userService) GetUserByID(id uuid.UUID) (*models.User, error) {
	return s.userRepo.GetByID(id)
}

func (s *userService) GetUsersByRole(role string) ([]models.User, error) {
	return s.userRepo.GetByRole(role)
}

func (s *userService) GetUsersByRolePaginated(role string, page, limit int) (*models.PaginatedUsersResponse, error) {
	users, total, err := s.userRepo.GetByRolePaginated(role, page, limit)
	if err != nil {
		return nil, err
	}

	totalPages := (total + limit - 1) / limit // Ceiling division

	return &models.PaginatedUsersResponse{
		Data: users,
		Pagination: models.PaginationInfo{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *userService) SearchUsers(query string, page, limit int) (*models.PaginatedUsersResponse, error) {
	// Validate search query
	if query == "" {
		return nil, repositories.ErrUserNotFound // or create a specific error for empty query
	}

	users, total, err := s.userRepo.SearchUsers(query, page, limit)
	if err != nil {
		return nil, err
	}

	totalPages := (total + limit - 1) / limit // Ceiling division

	return &models.PaginatedUsersResponse{
		Data: users,
		Pagination: models.PaginationInfo{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *userService) CreateUser(req *models.CreateUserRequest) (*models.User, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.GetByEmail(req.Email)
	if err == nil && existingUser != nil {
		return nil, repositories.ErrUserExists
	}

	// Hash password
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Email:       req.Email,
		Password:    hashedPassword,
		Status:      true, // Default status is true
		Role:        req.Role,
		GoogleID:    nil, // Explicitly set to nil - provider IDs are optional and only set via OAuth
		MicrosoftID: nil, // Explicitly set to nil - provider IDs are optional and only set via OAuth
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

    if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

    // If department IDs provided, set associations
    if req.DepartmentIDs != nil {
        if err := s.userRepo.ReplaceDepartments(user.ID, *req.DepartmentIDs); err != nil {
            return nil, err
        }
    }

    // Reload with preloaded relations (Departments)
    created, err := s.userRepo.GetByID(user.ID)
    if err != nil {
        return nil, err
    }
    return created, nil
}

func (s *userService) UpdateUser(id uuid.UUID, req *models.UpdateUserRequest) (*models.User, error) {
	// Get existing user
	existingUser, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.FirstName != nil {
		existingUser.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		existingUser.LastName = *req.LastName
	}
	if req.Email != nil {
		// Check if new email already exists
		if *req.Email != existingUser.Email {
			_, err := s.userRepo.GetByEmail(*req.Email)
			if err == nil {
				return nil, repositories.ErrUserExists
			}
		}
		existingUser.Email = *req.Email
	}
	if req.Role != nil {
		existingUser.Role = *req.Role
	}

    existingUser.UpdatedAt = time.Now()

    if err := s.userRepo.Update(id, existingUser); err != nil {
		return nil, err
	}

    // Replace departments if provided (pointer allows clearing with empty array)
    if req.DepartmentIDs != nil {
        if err := s.userRepo.ReplaceDepartments(id, *req.DepartmentIDs); err != nil {
            return nil, err
        }
    }

    // Reload with preloaded relations (Departments)
    updated, err := s.userRepo.GetByID(id)
    if err != nil {
        return nil, err
    }
    return updated, nil
}

func (s *userService) UpdateUserStatus(id uuid.UUID, status bool) error {
	return s.userRepo.UpdateStatus(id, status)
}

func (s *userService) ChangePassword(id uuid.UUID, req *models.ChangePasswordRequest) error {
	// Get user
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return err
	}

	// Verify current password only if provided (for non-admin users changing their own password)
	if req.CurrentPassword != nil && *req.CurrentPassword != "" {
		if err := auth.VerifyPassword(user.Password, *req.CurrentPassword); err != nil {
			return err
		}
	}

	// Hash new password
	hashedPassword, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	// Update password
	return s.userRepo.UpdatePassword(id, hashedPassword)
}

func (s *userService) ResetPassword(id uuid.UUID, req *models.ResetPasswordRequest) error {
	// Hash new password (using email as default password)
	hashedPassword, err := auth.HashPassword(req.Email)
	if err != nil {
		return err
	}

	// Update password
	return s.userRepo.UpdatePassword(id, hashedPassword)
}

func (s *userService) ForgotPassword(req *models.ForgotPasswordRequest) error {
	log.Printf("[FORGOT_PASSWORD] Processing request for email: %s", req.Email)
	
	// Check if user exists
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		log.Printf("[FORGOT_PASSWORD] User not found for email: %s", req.Email)
		return errors.New("user_not_found_silent")
	}

	// Check if user is active - don't send email if user is inactive
	if !user.Status {
		log.Printf("[FORGOT_PASSWORD] User found but inactive for email: %s", req.Email)
		return errors.New("user_not_found_silent")
	}

	log.Printf("[FORGOT_PASSWORD] User found: %s", user.Email)

	// Generate a secure random token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		log.Printf("[FORGOT_PASSWORD] [ERROR] Failed to generate token: %v", err)
		return errors.New("failed to generate reset token")
	}
	token := hex.EncodeToString(tokenBytes)

	// Delete any existing tokens for this user
	_ = s.tokenRepo.DeleteByUserID(user.ID)

	// Create new reset token (valid for 1 hour)
	resetToken := &models.PasswordResetToken{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		Used:      false,
	}

	if err := s.tokenRepo.Create(resetToken); err != nil {
		log.Printf("[FORGOT_PASSWORD] [ERROR] Failed to create reset token: %v", err)
		return errors.New("failed to create reset token")
	}

	// Build reset link
	resetLink := s.cfg.FrontendURL + "/reset-password?token=" + token

	// Send email with reset link
	userName := user.FirstName + " " + user.LastName
	
	if s.emailService == nil {
		log.Printf("[FORGOT_PASSWORD] [ERROR] Email service is nil!")
		return fmt.Errorf("email service not initialized")
	}
	
	if err := s.emailService.SendPasswordResetEmail(user.Email, resetLink, userName); err != nil {
		log.Printf("[FORGOT_PASSWORD] [ERROR] Failed to send email: %v", err)
		return fmt.Errorf("email sending failed: %w", err)
	}

	log.Printf("[FORGOT_PASSWORD] Password reset email sent successfully to %s", user.Email)
	return nil
}

func (s *userService) ValidateResetToken(token string) error {
	_, err := s.tokenRepo.GetByToken(token)
	if err != nil {
		return errors.New("invalid or expired reset token")
	}
	return nil
}

func (s *userService) GetResetTokenDetails(token string) (*models.PasswordResetToken, error) {
	return s.tokenRepo.GetByTokenAny(token)
}

func (s *userService) ResetPasswordWithToken(req *models.ResetPasswordWithTokenRequest) (*models.AuthResponse, error) {
	// Find the token
	resetToken, err := s.tokenRepo.GetByToken(req.Token)
	if err != nil {
		return nil, errors.New("invalid or expired reset token")
	}

	// Get the user
	user, err := s.userRepo.GetByID(resetToken.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Hash the new password
	hashedPassword, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Update the password
	if err := s.userRepo.UpdatePassword(user.ID, hashedPassword); err != nil {
		return nil, errors.New("failed to update password")
	}

	// Mark token as used
	_ = s.tokenRepo.MarkAsUsed(resetToken.ID)

	// Delete any other tokens for this user
	_ = s.tokenRepo.DeleteByUserID(user.ID)

	// Generate tokens for auto-login (like login endpoint)
	tokenPair, err := auth.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	response := &models.AuthResponse{
		User:         user,
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
	}

	return response, nil
}

func (s *userService) DeleteUser(id uuid.UUID) error {
	return s.userRepo.Delete(id)
}

func (s *userService) Login(req *models.LoginRequest) (*models.AuthResponse, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Verify password
	if err := auth.VerifyPassword(user.Password, req.Password); err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Check if user is active
	if !user.Status {
		return nil, errors.New("user account is inactive")
	}

	// Generate tokens
	tokenPair, err := auth.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	response := &models.AuthResponse{
		User:         user,
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
	}

	return response, nil
}

func (s *userService) OAuthLogin(req *models.OAuthLoginRequest) (*models.AuthResponse, error) {
	// Step 1: Verify the OAuth token with the provider
	var verifiedUser *oauth.OAuthUserInfo
	var verifyErr error

	switch req.Provider {
	case "google":
		verifiedUser, verifyErr = oauth.VerifyGoogleToken(req.AccessToken)
	case "microsoft":
		verifiedUser, verifyErr = oauth.VerifyMicrosoftToken(req.AccessToken)
	default:
		return nil, errors.New("invalid OAuth provider. Only 'google' and 'microsoft' are supported")
	}

	if verifyErr != nil || verifiedUser == nil || !verifiedUser.Valid {
		return nil, fmt.Errorf("invalid or expired OAuth token. Please try signing in again")
	}

	// Step 2: Verify the provider user ID matches
	// For Microsoft, the verified ID should match the oid (object ID) from the profile
	// Microsoft Graph API returns ID that might be in different format (with/without dashes)
	// Normalize both IDs by removing dashes for comparison
	// For Google, the verified ID should match the providerAccountId
	verifiedID := verifiedUser.ID
	providedID := req.ProviderUserID

	if req.Provider == "microsoft" {
		// Microsoft Graph API returns only the last 16 characters (the unique part of the UUID)
		// Frontend sends full UUID: "00000000-0000-0000-aed4-759185da1729"
		// Microsoft returns: "aed4759185da1729" (last 16 chars without dashes)
		// We need to extract the last segment from the provided UUID for comparison
		
		// Remove dashes from provided ID first
		providedIDNormalized := strings.ReplaceAll(providedID, "-", "")
		
		// Microsoft Graph API returns only the last 16 characters
		// Extract last 16 characters from normalized provided ID
		if len(providedIDNormalized) >= 16 {
			providedID = providedIDNormalized[len(providedIDNormalized)-16:]
		} else {
			providedID = providedIDNormalized
		}
		
		// Verified ID from Microsoft Graph API is already the last 16 chars
		// No need to normalize it further
	}

	if verifiedID != providedID {
		return nil, fmt.Errorf("OAuth user ID mismatch. Expected: %s, Got: %s. Please try signing in again", verifiedUser.ID, req.ProviderUserID)
	}

	// Step 3: Verify email matches
	if verifiedUser.Email != req.Email {
		return nil, errors.New("email mismatch. The email from OAuth provider doesn't match the provided email")
	}

	// Step 4: Check if user exists by provider ID
	// For Microsoft, we need to handle the ID format correctly:
	// - Microsoft Graph API returns only last 16 chars: "aed4759185da1729"
	// - Database might store full UUID or last 16 chars
	// - We'll try both formats when querying
	var user *models.User
	var err error

	switch req.Provider {
	case "google":
		user, err = s.userRepo.GetByGoogleID(verifiedUser.ID)
	case "microsoft":
		// Microsoft Graph API returns only last 16 chars
		// Try looking up with the verified ID (last 16 chars) first
		user, err = s.userRepo.GetByMicrosoftID(verifiedUser.ID)
		if err != nil {
			// Also try with full UUID format from frontend (if stored that way)
			// Extract last 16 chars from provided ID and try again
			providedIDNormalized := strings.ReplaceAll(req.ProviderUserID, "-", "")
			if len(providedIDNormalized) >= 16 {
				last16Chars := providedIDNormalized[len(providedIDNormalized)-16:]
				if last16Chars != verifiedUser.ID {
					user, err = s.userRepo.GetByMicrosoftID(last16Chars)
				}
			}

			// Also try full UUID format
			if err != nil && len(providedIDNormalized) == 32 {
				user, err = s.userRepo.GetByMicrosoftID(providedIDNormalized)
			}
		}
	}

	// Step 5: If user doesn't exist by provider ID, check if user exists by email and auto-link
	// IMPORTANT: Only proceed if Google/Microsoft token was verified (verifiedUser.Valid == true)
	// verifiedUser cannot be nil here due to earlier validation at line 450
	if err != nil {
		if !verifiedUser.Valid {
			return nil, fmt.Errorf("cannot auto-link account: OAuth token verification failed. Please try signing in again")
		}

		// Use VERIFIED email from Google/Microsoft (not the frontend-provided email)
		// This ensures we're linking based on verified identity, not potentially tampered data
		verifiedEmail := verifiedUser.Email
		if verifiedEmail == "" {
			return nil, fmt.Errorf("cannot auto-link account: verified email is empty")
		}

		// Check if user exists by VERIFIED email (not frontend-provided email)
		existingUser, emailErr := s.userRepo.GetByEmail(verifiedEmail)
		if emailErr == nil && existingUser != nil {
			// User exists with this verified email - auto-link the OAuth provider
			// Use VERIFIED provider ID (not frontend-provided ID)
			verifiedProviderID := verifiedUser.ID
			if verifiedProviderID == "" {
				return nil, fmt.Errorf("cannot auto-link account: verified provider ID is empty")
			}

			// For Microsoft, use the full UUID format from frontend for storage
			// This ensures consistency - we'll extract last 16 chars when querying
			if req.Provider == "microsoft" {
				// Store the full UUID format for consistency
				providedIDNormalized := strings.ReplaceAll(req.ProviderUserID, "-", "")
				if len(providedIDNormalized) == 32 {
					// Use full UUID format for storage (last 16 chars match verified ID)
					verifiedProviderID = providedIDNormalized
				}
			}

			if req.Provider == "google" && existingUser.GoogleID == nil {
				// Double-check: Verify Google ID is not already used by another account
				existingGoogleUser, _ := s.userRepo.GetByGoogleID(verifiedProviderID)
				if existingGoogleUser != nil {
					return nil, fmt.Errorf("this Google account is already linked to another user")
				}

				// Additional safety: Verify the existing user's email matches verified email
				if existingUser.Email != verifiedEmail {
					return nil, fmt.Errorf("email mismatch: existing account email doesn't match verified Google email")
				}

				// Auto-link Google account using VERIFIED data from Google
				existingUser.GoogleID = &verifiedProviderID
				if updateErr := s.userRepo.Update(existingUser.ID, existingUser); updateErr != nil {
					return nil, fmt.Errorf("failed to link Google account: %v", updateErr)
				}
				user = existingUser
				// Reload user with updated data
				user, err = s.userRepo.GetByID(user.ID)
				if err != nil {
					return nil, fmt.Errorf("failed to reload user after linking: %v", err)
				}
			} else if req.Provider == "microsoft" && existingUser.MicrosoftID == nil {
				// Double-check: Verify Microsoft ID is not already used by another account
				existingMicrosoftUser, _ := s.userRepo.GetByMicrosoftID(verifiedProviderID)
				if existingMicrosoftUser != nil {
					return nil, fmt.Errorf("this Microsoft account is already linked to another user")
				}

				// Additional safety: Verify the existing user's email matches verified email
				if existingUser.Email != verifiedEmail {
					return nil, fmt.Errorf("email mismatch: existing account email doesn't match verified Microsoft email")
				}

				// Auto-link Microsoft account using VERIFIED data from Microsoft
				existingUser.MicrosoftID = &verifiedProviderID
				if updateErr := s.userRepo.Update(existingUser.ID, existingUser); updateErr != nil {
					return nil, fmt.Errorf("failed to link Microsoft account: %v", updateErr)
				}
				user = existingUser
				// Reload user with updated data
				user, err = s.userRepo.GetByID(user.ID)
				if err != nil {
					return nil, fmt.Errorf("failed to reload user after linking: %v", err)
				}
			} else {
				// Account already linked to this provider but ID mismatch - shouldn't happen
				return nil, fmt.Errorf("account with email %s is already linked to %s, but provider ID doesn't match. Please contact an administrator", verifiedEmail, req.Provider)
			}
		} else {
			// User doesn't exist at all - no account found with verified email
			return nil, fmt.Errorf("no account found with this %s account. Please contact an administrator to create an account", req.Provider)
		}
	}

	// Step 6: Verify email matches
	if user.Email != verifiedUser.Email {
		return nil, errors.New("email mismatch. The account email doesn't match the OAuth email")
	}

	// Step 7: Check if user is active
	if !user.Status {
		return nil, errors.New("your account has been deactivated. Please contact an administrator")
	}

	// Step 8: Generate tokens
	tokenPair, err := auth.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, errors.New("failed to generate authentication tokens. Please try again")
	}

	response := &models.AuthResponse{
		User:         user,
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
	}

	return response, nil
}

func (s *userService) RefreshToken(refreshToken string) (*models.AuthResponse, error) {
	// Validate refresh token and generate new tokens
	tokenPair, err := auth.RefreshToken(refreshToken)
	if err != nil {
		return nil, err
	}

	// Get user info from token claims
	claims, err := auth.ValidateToken(refreshToken)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.GetByID(claims.UserID)
	if err != nil {
		return nil, err
	}

	// Check if user status is active
	if !user.Status {
		return nil, errors.New("your account has been deactivated. Please contact an administrator")
	}

	response := &models.AuthResponse{
		User:         user,
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
	}

	return response, nil
}
