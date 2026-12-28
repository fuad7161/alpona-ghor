// The Alpona Ghor shop: storefront and admin in one program.
// Content lives in PostgreSQL; photos and video live in a private Backblaze B2 bucket.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type App struct {
	db         *DB
	files      Storage
	adminToken string
	logins     loginLimiter
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := openDB(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()

	command := ""
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	if command == "migrate" { // openDB has just done it
		return nil
	}
	if command == "reset-password" {
		return resetPassword(ctx, db)
	}

	bucket, err := newB2(os.Getenv("B2_ENDPOINT"), os.Getenv("B2_KEY_ID"), os.Getenv("B2_APP_KEY"), os.Getenv("B2_BUCKET"))
	if err != nil {
		return err
	}
	switch command {
	case "":
	case "import":
		return importSeed(ctx, db, bucket, env("SEED_DIR", "seed"))
	default:
		return errors.New("usage: alpona-ghor [import | migrate | reset-password]")
	}

	app := &App{db: db, files: diskCache{bucket, env("MEDIA_CACHE_DIR", "cache")}, adminToken: os.Getenv("ADMIN_TOKEN")}
	if len(app.adminToken) < 32 {
		return errors.New("ADMIN_TOKEN must be at least 32 characters (create one with: openssl rand -hex 32)")
	}
	port := env("PORT", "8084")
	srv := &http.Server{Addr: ":" + port, Handler: app.routes(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: time.Minute}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(c)
	}()
	log.Printf("shop:  http://localhost:%s", port)
	log.Printf("admin: http://localhost:%s/admin", port)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()

	// Storefront
	mux.HandleFunc("GET /{$}", a.getPage)
	mux.HandleFunc("GET /quick/{id}", a.getQuickView)
	mux.HandleFunc("POST /bag", a.postBag)
	mux.HandleFunc("POST /order", a.postOrder)

	// Files
	mux.HandleFunc("GET /static/{file...}", getStatic)
	mux.HandleFunc("GET /media/{key...}", a.getMedia)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, static, "static/favicon.ico") })
	mux.HandleFunc("GET /robots.txt", a.getRobots)
	mux.HandleFunc("GET /sitemap.xml", a.getSitemap)
	mux.HandleFunc("GET /site.webmanifest", a.getManifest)

	// Addresses of the first version of the site
	mux.HandleFunc("GET /index.html", oldAddress)
	mux.HandleFunc("GET /shop.html", oldAddress)
	mux.HandleFunc("GET /product.html", oldAddress)

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := a.db.Ping(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, "ok")
	})

	a.adminRoutes(mux)

	// Refuses form posts coming from other websites (CSRF).
	protected := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		protected.ServeHTTP(w, r)
	})
}

func oldAddress(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	to := "/"
	switch {
	case q.Has("id"):
		to = Product{ID: q.Get("id")}.Link()
	case q.Has("cat"):
		to = Category{ID: q.Get("cat")}.Link()
	case r.URL.Path == "/index.html" && r.URL.RawQuery != "":
		to = "/?" + r.URL.RawQuery
	case r.URL.Path != "/index.html":
		to = "/?page=shop"
	}
	http.Redirect(w, r, to, http.StatusMovedPermanently)
}

func (a *App) fail(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Something went wrong. Please try again.", http.StatusInternalServerError)
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
