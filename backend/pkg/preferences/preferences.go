// Package preferences stores each user's dashboard settings.
package preferences

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"
	"nexus-feed/backend/pkg/auth"
	"nexus-feed/backend/pkg/database"
	"nexus-feed/backend/pkg/engine"
	"nexus-feed/backend/pkg/web"
)

const maxFeeBps = 1000

// FeesBps holds the user's taker fees in basis points (10 is 0.1%).
type FeesBps struct {
	Binance  float64 `json:"binance"`
	Coinbase float64 `json:"coinbase"`
}

// Taker returns the fees as the engine uses them.
func (f FeesBps) Taker() engine.TakerFees {
	return engine.TakerFees{"binance": f.Binance / 10000, "coinbase": f.Coinbase / 10000}
}

type Preferences struct {
	Watchlist  []string `json:"watchlist"`
	LastSymbol string   `json:"last_symbol"`
	FeesBps    FeesBps  `json:"fees_bps"`
}

// Service serves /api/me/preferences.
type Service struct {
	// OnSave is called after a user's settings change. Set it before serving requests.
	OnSave func(userID int64, saved Preferences)

	db       *database.DB
	symbols  []string
	defaults Preferences
}

// New creates the service. Users start with every symbol and the server's own fees.
func New(db *database.DB, symbols []string, fees engine.TakerFees) *Service {
	return &Service{db: db, symbols: symbols, defaults: Preferences{
		Watchlist:  symbols,
		LastSymbol: symbols[0],
		FeesBps:    FeesBps{Binance: fees["binance"] * 10000, Coinbase: fees["coinbase"] * 10000},
	}}
}

func (s *Service) Get(w http.ResponseWriter, r *http.Request, user auth.User) {
	p, err := s.Load(r.Context(), user.ID)
	if err != nil {
		web.Fail(w, "load preferences", err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

func (s *Service) Put(w http.ResponseWriter, r *http.Request, user auth.User) {
	var p Preferences
	if !web.ReadJSON(w, r, &p) {
		return
	}
	if message := s.check(p); message != "" {
		web.Error(w, http.StatusUnprocessableEntity, message)
		return
	}
	_, err := s.db.Exec(r.Context(), `
		INSERT INTO preferences (user_id, watchlist, last_symbol, binance_fee_bps, coinbase_fee_bps)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE SET
			watchlist = excluded.watchlist, last_symbol = excluded.last_symbol,
			binance_fee_bps = excluded.binance_fee_bps, coinbase_fee_bps = excluded.coinbase_fee_bps,
			updated_at = now()`,
		user.ID, p.Watchlist, p.LastSymbol, p.FeesBps.Binance, p.FeesBps.Coinbase)
	if err != nil {
		web.Fail(w, "save preferences", err)
		return
	}
	if s.OnSave != nil {
		s.OnSave(user.ID, p)
	}
	web.JSON(w, http.StatusOK, p)
}

// Load returns the user's saved settings, or the defaults.
func (s *Service) Load(ctx context.Context, userID int64) (Preferences, error) {
	var p Preferences
	err := s.db.QueryRow(ctx, `
		SELECT watchlist, last_symbol, binance_fee_bps, coinbase_fee_bps
		FROM preferences WHERE user_id = $1`, userID,
	).Scan(&p.Watchlist, &p.LastSymbol, &p.FeesBps.Binance, &p.FeesBps.Coinbase)
	if errors.Is(err, pgx.ErrNoRows) {
		return s.defaults, nil
	}
	return p, err
}

// check returns a message for the user, or an empty string when valid.
func (s *Service) check(p Preferences) string {
	if p.Watchlist == nil || len(p.Watchlist) > len(s.symbols) {
		return "The watchlist is not valid."
	}
	for i, symbol := range p.Watchlist {
		if !slices.Contains(s.symbols, symbol) || slices.Contains(p.Watchlist[:i], symbol) {
			return "The watchlist is not valid."
		}
	}
	if !slices.Contains(s.symbols, p.LastSymbol) {
		return "This market is not available."
	}
	for _, fee := range []float64{p.FeesBps.Binance, p.FeesBps.Coinbase} {
		if fee < 0 || fee > maxFeeBps {
			return "Fees must be between 0% and 10%."
		}
	}
	return ""
}
