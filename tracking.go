package api17track

import (
	"context"
	"net/http"

	"github.com/17track/17track-sdk-go/v2/internal/requestconfig"
	"github.com/17track/17track-sdk-go/v2/option"
	"github.com/17track/17track-sdk-go/v2/packages/apijson"
	"github.com/17track/17track-sdk-go/v2/packages/param"
)

// TrackingService ...
type TrackingService struct {
	Options []option.RequestOption
}

// NewTrackingService constructs a service that shares the client's request options.
func NewTrackingService(opts ...option.RequestOption) (r TrackingService) {
	r = TrackingService{}
	r.Options = opts
	return
}

// Query registered tracking numbers filtered by number list (up to 200 comma-separated), carrier, upload source, package status, tracking status, push status, and UTC time windows. Returns 1 page of up to 40 records; does not initiate a carrier fetch.
func (r *TrackingService) List(ctx context.Context, body TrackingListParams, opts ...option.RequestOption) (res *TrackListResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "gettracklist", body, opts...)
	if err != nil {
		return
	}
	res = &TrackListResponse{}
	err = cfg.Execute(res)
	return
}

// Permanently delete up to 40 registered tracking numbers from your account. Deletion cannot be undone; re-registering a deleted number consumes a new quota.
func (r *TrackingService) Delete(ctx context.Context, body TrackingDeleteParams, opts ...option.RequestOption) (res *BatchOperationResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "deletetrack", body, opts...)
	if err != nil {
		return
	}
	res = &BatchOperationResponse{}
	err = cfg.Execute(res)
	return
}

// Reassign the primary or last-mile carrier code for up to 40 actively tracked shipments. Each tracking number may change carriers at most 5 times.
func (r *TrackingService) ChangeCarrier(ctx context.Context, body TrackingChangeCarrierParams, opts ...option.RequestOption) (res *ChangeCarrierResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "changecarrier", body, opts...)
	if err != nil {
		return
	}
	res = &ChangeCarrierResponse{}
	err = cfg.Execute(res)
	return
}

// Update attached registration metadata (tag, additional tracking fields, lang, translation_mode, remark, order_no, order_time) for up to 40 registered tracking numbers.
func (r *TrackingService) ChangeInfo(ctx context.Context, body TrackingChangeInfoParams, opts ...option.RequestOption) (res *BatchOperationResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "changeinfo", body, opts...)
	if err != nil {
		return
	}
	res = &BatchOperationResponse{}
	err = cfg.Execute(res)
	return
}

// Retrieve the latest standardized status, 9-stage milestone timeline, shipping addresses, timeliness metrics, misc parcel info, and full carrier event history for up to 40 registered tracking numbers. Does not initiate a new carrier fetch.
func (r *TrackingService) GetInfo(ctx context.Context, body TrackingGetInfoParams, opts ...option.RequestOption) (res *TrackInfoResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "gettrackinfo", body, opts...)
	if err != nil {
		return
	}
	res = &TrackInfoResponse{}
	err = cfg.Execute(res)
	return
}

// Synchronously query tracking details for 1 tracking number per request (maximum timeout: 30 seconds). Unregistered numbers are not saved to your account; registered numbers trigger a webhook if tracking data changes. Supports cacheLevel=0 (Standard, 3h cache, default, 1 quota) and cacheLevel=1 (Instant, live carrier fetch, 10 quotas). Unsupported carriers: USPS (21051), Royal Mail (11031), Australia Post (1151), Direct Freight Express (101066), DHL eCommerce US (7047), and DHL Global Forwarding (100766).
func (r *TrackingService) GetRealTimeInfo(ctx context.Context, body TrackingGetRealTimeInfoParams, opts ...option.RequestOption) (res *TrackInfoResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "getRealTimeTrackInfo", body, opts...)
	if err != nil {
		return
	}
	res = &TrackInfoResponse{}
	err = cfg.Execute(res)
	return
}

// Queue up to 40 registered tracking numbers for manual webhook delivery through the universal push scheduler.
func (r *TrackingService) Push(ctx context.Context, body TrackingPushParams, opts ...option.RequestOption) (res *BatchOperationResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "push", body, opts...)
	if err != nil {
		return
	}
	res = &BatchOperationResponse{}
	err = cfg.Execute(res)
	return
}

// Submit up to 40 tracking numbers per batch (~400,000 numbers/hour capacity) for automated background tracking. Pass all known additional fields (destination postal code, ship date, etc.) and 17TRACK automatically selects what each carrier requires.
func (r *TrackingService) Register(ctx context.Context, body TrackingRegisterParams, opts ...option.RequestOption) (res *RegisterResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "register", body, opts...)
	if err != nil {
		return
	}
	res = &RegisterResponse{}
	err = cfg.Execute(res)
	return
}

// Restart automatic background tracking for up to 40 stopped tracking numbers. Each tracking number can only be restarted once.
func (r *TrackingService) Retrack(ctx context.Context, body TrackingRetrackParams, opts ...option.RequestOption) (res *BatchOperationResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "retrack", body, opts...)
	if err != nil {
		return
	}
	res = &BatchOperationResponse{}
	err = cfg.Execute(res)
	return
}

// Stop automatic background tracking and webhook notifications for up to 40 actively tracked shipments. Opposite of /retrack.
func (r *TrackingService) Stop(ctx context.Context, body TrackingStopParams, opts ...option.RequestOption) (res *BatchOperationResponse, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "stoptrack", body, opts...)
	if err != nil {
		return
	}
	res = &BatchOperationResponse{}
	err = cfg.Execute(res)
	return
}

type TrackingListParams struct {
	Number param.Opt[string] `json:"number,omitempty"`
	Carrier param.Opt[int64] `json:"carrier,omitempty"`
	DataOrigin TrackListQueryDataOrigin `json:"data_origin,omitempty"`
	PackageStatus LatestStatusStatus `json:"package_status,omitempty"`
	RegisterTimeFrom param.Opt[string] `json:"register_time_from,omitempty"`
	RegisterTimeTo param.Opt[string] `json:"register_time_to,omitempty"`
	TrackingStatus TrackListQueryTrackingStatus `json:"tracking_status,omitempty"`
	SyncStatus param.Opt[bool] `json:"sync_status,omitempty"`
	TrackTimeFrom param.Opt[string] `json:"track_time_from,omitempty"`
	TrackTimeTo param.Opt[string] `json:"track_time_to,omitempty"`
	PushTimeFrom param.Opt[string] `json:"push_time_from,omitempty"`
	PushTimeTo param.Opt[string] `json:"push_time_to,omitempty"`
	PushStatus TrackListQueryPushStatus `json:"push_status,omitempty"`
	PushStatusCode param.Opt[int64] `json:"push_status_code,omitempty"`
	StopTrackTimeFrom param.Opt[string] `json:"stop_track_time_from,omitempty"`
	StopTrackTimeTo param.Opt[string] `json:"stop_track_time_to,omitempty"`
	PageNo param.Opt[int64] `json:"page_no,omitempty"`
	OrderBy TrackListQueryOrderBy `json:"order_by,omitempty"`
}

func (r TrackingListParams) MarshalJSON() ([]byte, error) {
	return apijson.MarshalRoot(r)
}

type TrackingDeleteParams = []TrackNumberRef

type TrackingChangeCarrierParams = []ChangeCarrierItem

type TrackingChangeInfoParams = []ChangeInfoItem

type TrackingGetInfoParams = []TrackNumberRef

type TrackingGetRealTimeInfoParams = []RealTimeTrackItem

type TrackingPushParams = []TrackNumberRef

type TrackingRegisterParams = []RegisterItem

type TrackingRetrackParams = []TrackNumberRef

type TrackingStopParams = []TrackNumberRef
