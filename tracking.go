package api17track

import (
	"context"
	"net/http"

	"github.com/17track/17track-sdk-go/internal/requestconfig"
	"github.com/17track/17track-sdk-go/option"
	"github.com/17track/17track-sdk-go/packages/apijson"
	"github.com/17track/17track-sdk-go/packages/param"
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

// Search registered tracking numbers in v1 by carrier, integer package_state, push_state, tracking_state, and UTC time windows. Returns compact keys (`w1`, `w2`, `b`, `c`, `e`, `rt`, `tt`, `pt`, `ps`, `st`, `sr`, `ir`, `ts`, `mc`, `tag`).
func (r *TrackingService) List(ctx context.Context, body TrackingListParams, opts ...option.RequestOption) (res *TrackListResponseV1, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "gettracklist", body, opts...)
	if err != nil {
		return
	}
	res = &TrackListResponseV1{}
	err = cfg.Execute(res)
	return
}

// Delete registered tracking numbers from your account in v1.
func (r *TrackingService) Delete(ctx context.Context, body TrackingDeleteParams, opts ...option.RequestOption) (res *BatchResponseV1, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "deleteTrack", body, opts...)
	if err != nil {
		return
	}
	res = &BatchResponseV1{}
	err = cfg.Execute(res)
	return
}

// Change the primary or last-mile carrier code for up to 40 registered tracking numbers in v1.
func (r *TrackingService) ChangeCarrier(ctx context.Context, body TrackingChangeCarrierParams, opts ...option.RequestOption) (res *BatchResponseV1, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "changecarrier", body, opts...)
	if err != nil {
		return
	}
	res = &BatchResponseV1{}
	err = cfg.Execute(res)
	return
}

// Modify supplementary tracking info (`tag` and `param`) for a registered tracking number in v1. Note: v1 /changeinfo accepts a single JSON object.
func (r *TrackingService) ChangeInfo(ctx context.Context, body TrackingChangeInfoParams, opts ...option.RequestOption) (res *BatchResponseV1, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "changeinfo", body, opts...)
	if err != nil {
		return
	}
	res = &BatchResponseV1{}
	err = cfg.Execute(res)
	return
}

// Retrieve legacy v1 compact tracking information (`w1`, `w2`, `b`, `c`, `e`, `f`, `z0`, `z1`, `z2`, `z9`, `ygt*`, `ylt*`, `is*`, `ln*`, `hs`, `yt`, `zex`) for up to 40 registered tracking numbers.
func (r *TrackingService) GetInfo(ctx context.Context, body TrackingGetInfoParams, opts ...option.RequestOption) (res *TrackInfoResponseV1, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "gettrackinfo", body, opts...)
	if err != nil {
		return
	}
	res = &TrackInfoResponseV1{}
	err = cfg.Execute(res)
	return
}

// Queue up to 40 registered tracking numbers for manual webhook push delivery in Tracking API v1.
func (r *TrackingService) Push(ctx context.Context, body TrackingPushParams, opts ...option.RequestOption) (res *BatchResponseV1, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "push", body, opts...)
	if err != nil {
		return
	}
	res = &BatchResponseV1{}
	err = cfg.Execute(res)
	return
}

// Submit up to 40 tracking numbers per batch for automatic tracking in Tracking API v1 (deprecated; migrate to v2.4).
func (r *TrackingService) Register(ctx context.Context, body TrackingRegisterParams, opts ...option.RequestOption) (res *RegisterResponseV1, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "register", body, opts...)
	if err != nil {
		return
	}
	res = &RegisterResponseV1{}
	err = cfg.Execute(res)
	return
}

// Reactivate automatic tracking for up to 40 stopped tracking numbers in v1 (each number can be re-tracked once).
func (r *TrackingService) Retrack(ctx context.Context, body TrackingRetrackParams, opts ...option.RequestOption) (res *BatchResponseV1, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "retrack", body, opts...)
	if err != nil {
		return
	}
	res = &BatchResponseV1{}
	err = cfg.Execute(res)
	return
}

// Stop automatic tracking for up to 40 tracking numbers in v1.
func (r *TrackingService) Stop(ctx context.Context, body TrackingStopParams, opts ...option.RequestOption) (res *BatchResponseV1, err error) {
	opts = append(r.Options[:], opts...)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "stoptrack", body, opts...)
	if err != nil {
		return
	}
	res = &BatchResponseV1{}
	err = cfg.Execute(res)
	return
}

type TrackingListParams struct {
	Number param.Opt[string] `json:"number,omitempty"`
	Carrier param.Opt[int64] `json:"carrier,omitempty"`
	RegisterTimeFrom param.Opt[string] `json:"register_time_from,omitempty"`
	RegisterTimeTo param.Opt[string] `json:"register_time_to,omitempty"`
	TrackingTimeFrom param.Opt[string] `json:"tracking_time_from,omitempty"`
	TrackingTimeTo param.Opt[string] `json:"tracking_time_to,omitempty"`
	PushTimeFrom param.Opt[string] `json:"push_time_from,omitempty"`
	PushTimeTo param.Opt[string] `json:"push_time_to,omitempty"`
	PushState TrackListQueryV1PushState `json:"push_state,omitempty"`
	StopTimeFrom param.Opt[string] `json:"stop_time_from,omitempty"`
	StopTimeTo param.Opt[string] `json:"stop_time_to,omitempty"`
	PackageState TrackInfoResponseV1DataAcceptedItemTrackE `json:"package_state,omitempty"`
	TrackingState TrackListQueryV1TrackingState `json:"tracking_state,omitempty"`
	PageNo param.Opt[int64] `json:"page_no,omitempty"`
}

func (r TrackingListParams) MarshalJSON() ([]byte, error) {
	return apijson.MarshalRoot(r)
}

type TrackingDeleteParams = []DeleteTrackItemV1

type TrackingChangeCarrierParams = []ChangeCarrierItemV1

type TrackingChangeInfoParams struct {
	Number string `json:"number,required"`
	Carrier param.Opt[int64] `json:"carrier,omitempty"`
	Items ChangeInfoItemV1Items `json:"items,required"`
}

func (r TrackingChangeInfoParams) MarshalJSON() ([]byte, error) {
	return apijson.MarshalRoot(r)
}

type TrackingGetInfoParams = []TrackNumberRefV1

type TrackingPushParams = []TrackNumberRefV1

type TrackingRegisterParams = []RegisterItemV1

type TrackingRetrackParams = []TrackNumberRefV1

type TrackingStopParams = []TrackNumberRefV1
