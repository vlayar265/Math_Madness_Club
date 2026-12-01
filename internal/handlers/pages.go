package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
)

func (a *App) home(w http.ResponseWriter, r *http.Request) {
	classes, err := a.Store.Classes(true)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	news, err := a.Store.News(3)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	events, err := a.Store.UpcomingEvents(3)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, "home", map[string]any{
		"Classes": classes,
		"News":    news,
		"Events":  events,
	})
}

func (a *App) about(w http.ResponseWriter, r *http.Request) {
	teachers, err := a.Store.Teachers("teacher")
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	graduates, err := a.Store.Teachers("graduate")
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, "about", map[string]any{
		"Teachers":  teachers,
		"Graduates": graduates,
	})
}

func (a *App) schedule(w http.ResponseWriter, r *http.Request) {
	classes, err := a.Store.Classes(true)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, "schedule", map[string]any{"Classes": classes})
}

func (a *App) newsList(w http.ResponseWriter, r *http.Request) {
	news, err := a.Store.News(50)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, "news", map[string]any{"News": news})
}

func (a *App) newsItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		a.notFound(w, r)
		return
	}
	item, err := a.Store.NewsItem(id)
	if errors.Is(err, sql.ErrNoRows) {
		a.notFound(w, r)
		return
	}
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, "news_item", map[string]any{"Item": item})
}

func (a *App) events(w http.ResponseWriter, r *http.Request) {
	upcoming, err := a.Store.UpcomingEvents(50)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	past, err := a.Store.PastEvents(20)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, "events", map[string]any{
		"Upcoming": upcoming,
		"Past":     past,
	})
}

func (a *App) achievements(w http.ResponseWriter, r *http.Request) {
	list, err := a.Store.Achievements()
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, "achievements", map[string]any{"Items": list})
}

func (a *App) trainers(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, http.StatusOK, "trainers", nil)
}

func (a *App) privacy(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, http.StatusOK, "privacy", nil)
}
