package handlers

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/vlayar265/Math_Madness_Club/internal/auth"
	"github.com/vlayar265/Math_Madness_Club/internal/config"
	"github.com/vlayar265/Math_Madness_Club/internal/store"
)

type page struct {
	t      *template.Template
	layout string
}

type App struct {
	Store *store.Store
	Auth  *auth.Auth
	Cfg   config.Config

	pages      map[string]page
	regLimit   *auth.Limiter
	loginLimit *auth.Limiter
	loc        *time.Location
}

func New(st *store.Store, a *auth.Auth, cfg config.Config, fsys fs.FS, loc *time.Location) (*App, error) {
	pages, err := loadPages(fsys)
	if err != nil {
		return nil, err
	}
	return &App{
		Store:      st,
		Auth:       a,
		Cfg:        cfg,
		pages:      pages,
		regLimit:   auth.NewLimiter(6, time.Hour),
		loginLimit: auth.NewLimiter(8, 15*time.Minute),
		loc:        loc,
	}, nil
}

func loadPages(fsys fs.FS) (map[string]page, error) {
	groups := []struct{ dir, layout, prefix string }{
		{"templates/pages", "templates/layouts/base.html", ""},
		{"templates/admin", "templates/layouts/admin.html", "admin/"},
	}
	out := map[string]page{}
	for _, g := range groups {
		files, err := fs.Glob(fsys, g.dir+"/*.html")
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			name := g.prefix + strings.TrimSuffix(path.Base(f), ".html")
			t, err := template.New(path.Base(g.layout)).Funcs(funcMap()).ParseFS(fsys, g.layout, f)
			if err != nil {
				return nil, fmt.Errorf("template %s: %w", f, err)
			}
			out[name] = page{t: t, layout: path.Base(g.layout)}
		}
	}
	return out, nil
}

// Routes wires every URL of the site.
func (a *App) Routes(static http.Handler) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/", cacheStatic(static)))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := a.Store.DB.Ping(); err != nil {
			http.Error(w, "db down", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, "ok")
	})
	mux.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, "User-agent: *\nDisallow: /admin\nDisallow: /register/success\n")
	})

	// public pages
	mux.HandleFunc("GET /{$}", a.home)
	mux.HandleFunc("GET /about", a.about)
	mux.HandleFunc("GET /schedule", a.schedule)
	mux.HandleFunc("GET /news", a.newsList)
	mux.HandleFunc("GET /news/{id}", a.newsItem)
	mux.HandleFunc("GET /events", a.events)
	mux.HandleFunc("GET /achievements", a.achievements)
	mux.HandleFunc("GET /trainers", a.trainers)
	mux.HandleFunc("GET /privacy", a.privacy)

	// registration
	mux.HandleFunc("GET /register", a.registerForm)
	mux.HandleFunc("POST /register", a.registerSubmit)
	mux.HandleFunc("GET /register/success", a.registerSuccess)

	// admin
	mux.HandleFunc("GET /admin/login", a.adminLoginForm)
	mux.HandleFunc("POST /admin/login", a.adminLogin)
	mux.HandleFunc("POST /admin/logout", a.adminOnly(a.adminLogout))
	mux.HandleFunc("GET /admin", a.adminOnly(a.adminDashboard))
	mux.HandleFunc("GET /admin/registrations.csv", a.adminOnly(a.adminCSV))
	mux.HandleFunc("POST /admin/registrations/{id}/delete", a.adminOnly(a.adminDeleteRegistration))
	mux.HandleFunc("GET /admin/e/{slug}", a.adminOnly(a.adminEntityPage))
	mux.HandleFunc("POST /admin/e/{slug}", a.adminOnly(a.adminEntitySave))
	mux.HandleFunc("POST /admin/e/{slug}/{id}/delete", a.adminOnly(a.adminEntityDelete))

	mux.HandleFunc("/", a.notFound) // anything else

	return recoverPanic(securityHeaders(a.Cfg.CookieSecure, limitBody(mux)))
}

// ---------- rendering ----------

func (a *App) render(w http.ResponseWriter, r *http.Request, status int, name string, data map[string]any) {
	p, ok := a.pages[name]
	if !ok {
		log.Printf("unknown template %q", name)
		http.Error(w, "Помилка сервера", http.StatusInternalServerError)
		return
	}
	if data == nil {
		data = map[string]any{}
	}
	data["Path"] = r.URL.Path
	data["Cfg"] = a.Cfg
	data["Year"] = time.Now().In(a.loc).Year()
	if a.Auth.LoggedIn(r) {
		data["IsAdmin"] = true
		data["CSRF"] = a.Auth.CSRFToken(r)
	}

	var buf bytes.Buffer
	if err := p.t.ExecuteTemplate(&buf, p.layout, data); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "Помилка сервера", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if strings.HasPrefix(name, "admin/") {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	}
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

func (a *App) notFound(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, http.StatusNotFound, "404", nil)
}

func (a *App) serverError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	a.render(w, r, http.StatusInternalServerError, "500", nil)
}

// ---------- middleware ----------

func recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("panic: %v", v)
				http.Error(w, "Помилка сервера", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(secure bool, next http.Handler) http.Handler {
	const csp = "default-src 'self'; " +
		"style-src 'self' https://fonts.googleapis.com; " +
		"font-src https://fonts.gstatic.com; " +
		"img-src 'self' data:; " +
		"script-src 'self'; " +
		"form-action 'self'; " +
		"frame-ancestors 'none'; base-uri 'self'"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if secure {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB
		}
		next.ServeHTTP(w, r)
	})
}

func cacheStatic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		next.ServeHTTP(w, r)
	})
}
