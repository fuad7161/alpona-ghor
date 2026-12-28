package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookie = "admin_session"
	sessionDays   = 30
	minPassword   = 10
	maxPassword   = 72 // bcrypt's limit, in bytes
)

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// admin lets only a logged-in admin through.
func (a *App) admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok, err := a.loggedIn(r)
		if err != nil {
			a.fail(w, err)
			return
		}
		if !ok {
			if r.Header.Get("HX-Request") == "true" {
				w.Header().Set("HX-Redirect", "/admin/login") // htmx opens the login page
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func (a *App) loggedIn(r *http.Request) (bool, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return false, nil
	}
	var ok bool
	err = a.db.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM sessions WHERE token_hash = $1 AND expires_at > now())`, hashToken(c.Value)).Scan(&ok)
	return ok, err
}

// checkPassword compares with the saved password, or with ADMIN_TOKEN until one is set.
func (a *App) checkPassword(ctx context.Context, password string) (bool, error) {
	var hash string
	err := a.db.QueryRow(ctx, `SELECT hash FROM admin_password`).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return subtle.ConstantTimeCompare(hashToken(password), hashToken(a.adminToken)) == 1, nil
	}
	if err != nil {
		return false, err
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil, nil
}

func (a *App) getLogin(w http.ResponseWriter, r *http.Request) {
	if ok, _ := a.loggedIn(r); ok {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	a.render(w, http.StatusOK, "login", "")
}

func (a *App) postLogin(w http.ResponseWriter, r *http.Request) {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if !a.logins.allow(ip) {
		a.render(w, http.StatusTooManyRequests, "login", "Too many tries. Wait a few minutes and try again.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	ok, err := a.checkPassword(r.Context(), r.FormValue("password"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if !ok {
		a.render(w, http.StatusUnauthorized, "login", "Wrong password.")
		return
	}
	a.logins.reset(ip)
	if err := a.startSession(w, r); err != nil {
		a.fail(w, err)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (a *App) startSession(w http.ResponseWriter, r *http.Request) error {
	token := rand.Text()
	expires := time.Now().AddDate(0, 0, sessionDays)
	if _, err := a.db.Exec(r.Context(), `DELETE FROM sessions WHERE expires_at < now()`); err != nil {
		return err
	}
	if _, err := a.db.Exec(r.Context(), `INSERT INTO sessions VALUES ($1, $2)`, hashToken(token), expires); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: token, Path: "/admin", Expires: expires,
		HttpOnly: true, Secure: isHTTPS(r), SameSite: http.SameSiteLaxMode})
	return nil
}

func (a *App) postLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if _, err := a.db.Exec(r.Context(), `DELETE FROM sessions WHERE token_hash = $1`, hashToken(c.Value)); err != nil {
			a.fail(w, err)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Path: "/admin", MaxAge: -1})
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

func (a *App) postPassword(w http.ResponseWriter, r *http.Request) {
	ok, err := a.checkPassword(r.Context(), r.FormValue("current"))
	if err != nil {
		a.fail(w, err)
		return
	}
	next := r.FormValue("new")
	switch {
	case !ok:
		a.problem(w, userError("The current password is wrong."))
		return
	case len([]rune(next)) < minPassword:
		a.problem(w, userError(fmt.Sprintf("Use at least %d characters.", minPassword)))
		return
	case len(next) > maxPassword:
		a.problem(w, userError("That password is too long."))
		return
	case next != r.FormValue("again"):
		a.problem(w, userError("The two new passwords are not the same."))
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if err != nil {
		a.fail(w, err)
		return
	}
	// Every other login ends, in case the old password was known to someone else.
	err = pgx.BeginFunc(r.Context(), a.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `INSERT INTO admin_password (hash) VALUES ($1) ON CONFLICT (only_row) DO UPDATE SET hash = excluded.hash`, string(hash)); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `DELETE FROM sessions`)
		return err
	})
	if err == nil {
		err = a.startSession(w, r)
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	say(w, "Password changed.", "formReset")
	w.WriteHeader(http.StatusNoContent)
}

// resetPassword goes back to logging in with ADMIN_TOKEN.
func resetPassword(ctx context.Context, db *DB) error {
	if _, err := db.Exec(ctx, `DELETE FROM admin_password`); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `DELETE FROM sessions`); err != nil {
		return err
	}
	fmt.Println("Done. Log in with the ADMIN_TOKEN from .env, then choose a new password.")
	return nil
}

// loginLimiter slows down password guessing: 10 tries per address every 5 minutes.
type loginLimiter struct {
	mu    sync.Mutex
	since time.Time
	tries map[string]int
}

func (l *loginLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.tries == nil || time.Since(l.since) > 5*time.Minute {
		l.tries, l.since = map[string]int{}, time.Now()
	}
	l.tries[ip]++
	return l.tries[ip] <= 10
}

func (l *loginLimiter) reset(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.tries, ip)
}
