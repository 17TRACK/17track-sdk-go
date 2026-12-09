package api17track

import (
	"os"

	"github.com/17track/17track-sdk-go/v2/option"
)

// Client is the 17TRACK API client.
type Client struct {
	Options []option.RequestOption
	AirCargo AirCargoService
	Quota QuotaService
	Tracking TrackingService
}

// NewClient creates a client seeded with the credential from 17TRACK_API_KEY.
func NewClient(opts ...option.RequestOption) (r Client) {
	defaults := []option.RequestOption{}
	if value, ok := os.LookupEnv("17TRACK_API_KEY"); ok {
		defaults = append(defaults, option.WithAPIKey(value))
	}
	opts = append(defaults, opts...)
	r = Client{Options: opts}
	r.AirCargo = NewAirCargoService(opts...)
	r.Quota = NewQuotaService(opts...)
	r.Tracking = NewTrackingService(opts...)
	return
}
