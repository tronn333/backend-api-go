// Package apperr defines sentinel errors for domain-level failures.
// Services and repositories return these, and HTTP handlers map them to
// status codes using errors.Is.
package apperr

import "errors"

var (
	// ErrEmailAlreadyRegistered indicates a registration attempt with an email that is already in use.
	ErrEmailAlreadyRegistered = errors.New("email already registered")
	// ErrInvalidCredentials indicates a login attempt with an incorrect email or password.
	ErrInvalidCredentials = errors.New("invalid email or password")

	// ErrUserNotFound indicates a requested user does not exist.
	ErrUserNotFound = errors.New("user not found")

	// ErrProductNotFound indicates a requested product does not exist.
	ErrProductNotFound = errors.New("product not found")
	// ErrProductForbidden indicates a user tried to modify a product they don't own.
	ErrProductForbidden = errors.New("forbidden: you do not own this product")

	// ErrInsufficientStock indicates a purchase exceeds the available stock.
	ErrInsufficientStock = errors.New("insufficient stock")
	// ErrPurchaseNotFound indicates a requested purchase does not exist.
	ErrPurchaseNotFound = errors.New("purchase not found")
	// ErrPurchaseForbidden indicates a user tried to access a purchase they don't own.
	ErrPurchaseForbidden = errors.New("forbidden: you do not own this purchase")
	// ErrPurchaseNotCancellable indicates a purchase is in a state that cannot be cancelled.
	ErrPurchaseNotCancellable = errors.New("purchase cannot be cancelled in its current status")
)
