package api17track

import (
	"context"
	"net/http"

	"github.com/17track/17track-sdk-go/v2/internal/requestconfig"
	"github.com/17track/17track-sdk-go/v2/option"
	"github.com/17track/17track-sdk-go/v2/packages/apijson"
	"github.com/17track/17track-sdk-go/v2/packages/param"
)

// AirCargoService ...
type AirCargoService struct {
	Options []option.RequestOption
}

// NewAirCargoService constructs a service that shares the client's request options.
func NewAirCargoService(opts ...option.RequestOption) (r AirCargoService) {
	r = AirCargoService{}
	r.Options = opts
	return
}

// Query registered Air Waybills (1 page per call, 40 records per page) filtered by number, airline ICAO code, package status, auto-tracking status, push status, and timestamps. Does not initiate a new airline fetch.
func (r *AirCargoService) List(ctx context.Context, body AirCargoListParams, opts ...option.RequestOption) (res *AwbTrackListResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "awb/v2/gettracklist", body, opts...)
	if err != nil {
		return
	}
	res = &AwbTrackListResponse{}
	err = cfg.Execute(res)
	return
}

// Delete up to 40 registered Air Waybill numbers. Deleted waybills stop tracking and no longer trigger push notifications.
func (r *AirCargoService) Delete(ctx context.Context, body AirCargoDeleteParams, opts ...option.RequestOption) (res *AwbBatchResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "awb/v2/deletetrack", body, opts...)
	if err != nil {
		return
	}
	res = &AwbBatchResponse{}
	err = cfg.Execute(res)
	return
}

// Retrieve complete Air Waybill details including active latest flight, airport routes, basic AWB info, flight transport legs (`std`/`sta`/`etd`/`eta`/`atd`/`ata`/`utd`/`uta`), and airline cargo tracking events for up to 40 AWB numbers. Does not start a new query.
func (r *AirCargoService) GetInfo(ctx context.Context, body AirCargoGetInfoParams, opts ...option.RequestOption) (res *AwbTrackInfoResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "awb/v2/gettrackinfo", body, opts...)
	if err != nil {
		return
	}
	res = &AwbTrackInfoResponse{}
	err = cfg.Execute(res)
	return
}

// Trigger an immediate `AWB_UPDATED` webhook push to your configured endpoint for up to 40 Air Waybill numbers.
func (r *AirCargoService) Push(ctx context.Context, body AirCargoPushParams, opts ...option.RequestOption) (res *AwbBatchResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "awb/v2/push", body, opts...)
	if err != nil {
		return
	}
	res = &AwbBatchResponse{}
	err = cfg.Execute(res)
	return
}

// Register up to 40 Air Waybill numbers (`3 digits + hyphen + 8 digits`, e.g. `172-56846414`) in 17TRACK's automatic tracking system. Airline is resolved automatically from the 3-digit IATA prefix.
func (r *AirCargoService) Register(ctx context.Context, body AirCargoRegisterParams, opts ...option.RequestOption) (res *AwbBatchResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "awb/v2/register", body, opts...)
	if err != nil {
		return
	}
	res = &AwbBatchResponse{}
	err = cfg.Execute(res)
	return
}

// Reactivate automatic airline tracking for up to 40 stopped Air Waybill numbers. Each waybill can only be reactivated once.
func (r *AirCargoService) Retrack(ctx context.Context, body AirCargoRetrackParams, opts ...option.RequestOption) (res *AwbBatchResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "awb/v2/retrack", body, opts...)
	if err != nil {
		return
	}
	res = &AwbBatchResponse{}
	err = cfg.Execute(res)
	return
}

// Stop automatic airline tracking and webhook notifications for up to 40 Air Waybill numbers. Stopped waybills can be reactivated once via /retrack.
func (r *AirCargoService) Stop(ctx context.Context, body AirCargoStopParams, opts ...option.RequestOption) (res *AwbBatchResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "awb/v2/stoptrack", body, opts...)
	if err != nil {
		return
	}
	res = &AwbBatchResponse{}
	err = cfg.Execute(res)
	return
}

type AirCargoListParams struct {
	Number param.Opt[string] `json:"number,omitempty"`
	Icao param.Opt[string] `json:"icao,omitempty"`
	RegisterTimeFrom param.Opt[string] `json:"register_time_from,omitempty"`
	RegisterTimeTo param.Opt[string] `json:"register_time_to,omitempty"`
	TrackTimeFrom param.Opt[string] `json:"track_time_from,omitempty"`
	TrackTimeTo param.Opt[string] `json:"track_time_to,omitempty"`
	TrackingStatus TrackListQueryTrackingStatus `json:"tracking_status,omitempty"`
	PushTimeFrom param.Opt[string] `json:"push_time_from,omitempty"`
	PushTimeTo param.Opt[string] `json:"push_time_to,omitempty"`
	PushStatus TrackListQueryPushStatus `json:"push_status,omitempty"`
	StopTrackTimeFrom param.Opt[string] `json:"stop_track_time_from,omitempty"`
	StopTrackTimeTo param.Opt[string] `json:"stop_track_time_to,omitempty"`
	PackageStatus AwbTrackListQueryPackageStatus `json:"package_status,omitempty"`
	OrderBy TrackListQueryOrderBy `json:"order_by,omitempty"`
	PageNo param.Opt[int64] `json:"page_no,omitempty"`
}

func (r AirCargoListParams) MarshalJSON() ([]byte, error) {
	return apijson.MarshalRoot(r)
}

type AirCargoDeleteParams = []AwbNumberRef

type AirCargoGetInfoParams = []AwbNumberRef

type AirCargoPushParams = []AwbNumberRef

type AirCargoRegisterParams = []AwbRegisterItem

type AirCargoRetrackParams = []AwbNumberRef

type AirCargoStopParams = []AwbNumberRef
