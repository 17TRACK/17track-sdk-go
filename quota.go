package api17track

import (
	"context"
	"net/http"

	"github.com/17track/17track-sdk-go/v2/internal/requestconfig"
	"github.com/17track/17track-sdk-go/v2/option"
)

// QuotaService ...
type QuotaService struct {
	Options []option.RequestOption
}

// NewQuotaService constructs a service that shares the client's request options.
func NewQuotaService(opts ...option.RequestOption) (r QuotaService) {
	r = QuotaService{}
	r.Options = opts
	return
}

// Query total quota, used quota, remaining quota, today's usage, daily quota limit, and free email quota for the authenticated 17TRACK API key. No request parameters required.
func (r *QuotaService) Get(ctx context.Context, opts ...option.RequestOption) (res *QuotaResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "getquota", nil, opts...)
	if err != nil {
		return
	}
	res = &QuotaResponse{}
	err = cfg.Execute(res)
	return
}
