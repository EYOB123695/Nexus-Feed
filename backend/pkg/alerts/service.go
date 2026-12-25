// Package alerts tells users when a price or a trade between exchanges reaches their limit.
package alerts

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"nexus-feed/backend/pkg/auth"
	"nexus-feed/backend/pkg/database"
	"nexus-feed/backend/pkg/preferences"
	"nexus-feed/backend/pkg/types"
	"nexus-feed/backend/pkg/web"
)

const (
	maxWaiting   = 20
	historyLimit = 50
	retryDelay   = 5 * time.Second
)

// Alert is a rule and, once its condition came true, when and at which value.
type Alert struct {
	ID             int64      `json:"id"`
	Symbol         string     `json:"symbol"`
	Kind           Kind       `json:"kind"`
	Threshold      float64    `json:"threshold"`
	CreatedAt      time.Time  `json:"created_at"`
	TriggeredAt    *time.Time `json:"triggered_at"`
	TriggeredValue *float64   `json:"triggered_value"`
}

// Service serves /api/me/alerts and watches the market for every user.
type Service struct {
	db          *database.DB
	symbols     []string
	preferences *preferences.Service
	watcher     *watcher
}

func New(db *database.DB, symbols []string, userPreferences *preferences.Service) *Service {
	s := &Service{db: db, symbols: symbols, preferences: userPreferences, watcher: newWatcher()}
	userPreferences.OnSave = func(userID int64, saved preferences.Preferences) {
		s.watcher.setFees(userID, saved.FeesBps.Taker())
	}
	return s
}

// Check compares a new book with the waiting alerts. It never blocks.
func (s *Service) Check(book types.ConsolidatedBook) { s.watcher.check(book) }

// Run loads the waiting alerts, then saves triggered ones until ctx is canceled.
func (s *Service) Run(ctx context.Context) {
	retry(ctx, "load alerts", func() error { return s.loadWaiting(ctx) })
	for {
		select {
		case <-ctx.Done():
			return
		case t := <-s.watcher.triggers:
			retry(ctx, "save a triggered alert", func() error {
				_, err := s.db.Exec(ctx, `
					UPDATE alerts SET triggered_at = $2, triggered_value = $3
					WHERE id = $1 AND triggered_at IS NULL`, t.id, t.at, t.value)
				return err
			})
		}
	}
}

// retry repeats action until it works. If the server stops first, the alert is still waiting in
// the database and will trigger again after the restart.
func retry(ctx context.Context, name string, action func() error) {
	for {
		err := action()
		if err == nil || ctx.Err() != nil {
			return
		}
		log.Printf("[Alerts] Could not %s: %v. Retrying in %v.", name, err, retryDelay)
		select {
		case <-ctx.Done():
			return
		case <-time.After(retryDelay):
		}
	}
}

func (s *Service) loadWaiting(ctx context.Context) error {
	rows, err := s.db.Query(ctx, `SELECT id, user_id, symbol, kind, threshold FROM alerts WHERE triggered_at IS NULL`)
	if err != nil {
		return err
	}
	rules, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (r rule, err error) {
		err = row.Scan(&r.id, &r.userID, &r.symbol, &r.kind, &r.threshold)
		return r, err
	})
	if err != nil {
		return err
	}
	for _, r := range rules {
		if err := s.watch(ctx, r); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) watch(ctx context.Context, r rule) error {
	settings, err := s.preferences.Load(ctx, r.userID)
	if err != nil {
		return err
	}
	s.watcher.add(r, settings.FeesBps.Taker())
	return nil
}

// List returns the waiting alerts and the latest triggered ones, newest first.
func (s *Service) List(w http.ResponseWriter, r *http.Request, user auth.User) {
	rows, err := s.db.Query(r.Context(), `
		SELECT id, symbol, kind, threshold, created_at, triggered_at, triggered_value FROM alerts
		WHERE user_id = $1
		ORDER BY triggered_at DESC NULLS FIRST, id DESC LIMIT $2`, user.ID, maxWaiting+historyLimit)
	if err != nil {
		web.Fail(w, "list alerts", err)
		return
	}
	alerts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Alert])
	if err != nil {
		web.Fail(w, "list alerts", err)
		return
	}
	web.JSON(w, http.StatusOK, alerts)
}

func (s *Service) Create(w http.ResponseWriter, r *http.Request, user auth.User) {
	var input struct {
		Symbol    string  `json:"symbol"`
		Kind      Kind    `json:"kind"`
		Threshold float64 `json:"threshold"`
	}
	if !web.ReadJSON(w, r, &input) {
		return
	}
	alert := Alert{Symbol: input.Symbol, Kind: input.Kind, Threshold: input.Threshold}
	if message := s.checkInput(alert); message != "" {
		web.Error(w, http.StatusUnprocessableEntity, message)
		return
	}

	err := s.db.QueryRow(r.Context(), `
		INSERT INTO alerts (user_id, symbol, kind, threshold)
		SELECT $1::bigint, $2, $3, $4
		WHERE (SELECT count(*) FROM alerts WHERE user_id = $1 AND triggered_at IS NULL) < $5
		RETURNING id, created_at`,
		user.ID, alert.Symbol, alert.Kind, alert.Threshold, maxWaiting).Scan(&alert.ID, &alert.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		web.Error(w, http.StatusConflict, "You can have 20 waiting alerts. Remove one first.")
		return
	}
	if err == nil {
		err = s.watch(r.Context(), rule{alert.ID, user.ID, alert.Symbol, alert.Kind, alert.Threshold})
	}
	if err != nil {
		web.Fail(w, "create alert", err)
		return
	}
	web.JSON(w, http.StatusCreated, alert)
}

// Delete removes one of the user's own alerts. Removing a missing one is not an error.
func (s *Service) Delete(w http.ResponseWriter, r *http.Request, user auth.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusBadRequest, "The request could not be read.")
		return
	}
	tag, err := s.db.Exec(r.Context(), `DELETE FROM alerts WHERE id = $1 AND user_id = $2`, id, user.ID)
	if err != nil {
		web.Fail(w, "delete alert", err)
		return
	}
	if tag.RowsAffected() > 0 {
		s.watcher.remove(id)
	}
	w.WriteHeader(http.StatusNoContent)
}

// checkInput returns a message for the user, or an empty string when valid.
func (s *Service) checkInput(alert Alert) string {
	if !slices.Contains(s.symbols, alert.Symbol) {
		return "This market is not available."
	}
	switch alert.Kind {
	case PriceAbove, PriceBelow:
		if alert.Threshold <= 0 || alert.Threshold > 1e9 {
			return "Enter a price above zero."
		}
	case ProfitAbove:
		if alert.Threshold < -100 || alert.Threshold > 100 {
			return "Enter a profit between -100% and 100%."
		}
	default:
		return "Choose what to watch."
	}
	return ""
}
