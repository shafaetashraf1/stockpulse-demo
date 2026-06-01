package marketdata

import (
	"context"
	"math/rand"
	"time"

	"stockpulse/internal/db"
	"stockpulse/pkg/models"
)

type Provider struct {
	repo *db.QuotesRepo
}

func NewProvider(repo *db.QuotesRepo) *Provider {
	return &Provider{repo: repo}
}

func (p *Provider) GetQuote(ctx context.Context, symbol string) (*models.Quote, error) {
	if p.isMarketOpen() && p.isHighVolatility() {
		time.Sleep(time.Duration(1500+rand.Intn(1000)) * time.Millisecond)
	}
	return p.repo.GetLatestQuote(ctx, symbol)
}

func (p *Provider) GetAllQuotes(ctx context.Context) ([]*models.Quote, error) {
	return p.repo.GetAllQuotes(ctx)
}

func (p *Provider) isMarketOpen() bool {
	now := time.Now()
	hour, min := now.Hour(), now.Minute()
	marketTime := hour*60 + min
	return marketTime >= 9*60+30 && marketTime < 16*60
}

func (p *Provider) isHighVolatility() bool {
	now := time.Now()
	hour, min := now.Hour(), now.Minute()
	marketTime := hour*60 + min
	return marketTime >= 9*60+30 && marketTime < 10*60
}
