package api17track

// RegisterItemV1 ...
type RegisterItemV1 struct {
	Number string `json:"number"`
	ExtraParam string `json:"extra_param,omitempty"`
	Carrier int64 `json:"carrier,omitempty"`
	FinalCarrier int64 `json:"final_carrier,omitempty"`
	AutoDetection bool `json:"auto_detection,omitempty"`
	Tag string `json:"tag,omitempty"`
}

// RegisterResponseV1 ...
type RegisterResponseV1 struct {
	Code int64 `json:"code,omitempty"`
	Data RegisterResponseV1Data `json:"data,omitempty"`
}

// RegisterResponseV1Data ...
type RegisterResponseV1Data struct {
	Accepted []RegisterResponseV1DataAcceptedItem `json:"accepted,omitempty"`
	Rejected []RegisterResponseV1DataRejectedItem `json:"rejected,omitempty"`
}

// RegisterResponseV1DataAcceptedItem ...
type RegisterResponseV1DataAcceptedItem struct {
	Origin int64 `json:"origin,omitempty"`
	Number string `json:"number,omitempty"`
	Carrier int64 `json:"carrier,omitempty"`
}

// RegisterResponseV1DataRejectedItem ...
type RegisterResponseV1DataRejectedItem struct {
	Number string `json:"number,omitempty"`
	Carrier int64 `json:"carrier,omitempty"`
	Error ErrorDetailV1 `json:"error,omitempty"`
}

// ErrorDetailV1 ...
type ErrorDetailV1 struct {
	Code int64 `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// TrackNumberRefV1 ...
type TrackNumberRefV1 struct {
	Number string `json:"number"`
	Carrier int64 `json:"carrier,omitempty"`
}

// TrackInfoResponseV1 ...
type TrackInfoResponseV1 struct {
	Code int64 `json:"code,omitempty"`
	Data TrackInfoResponseV1Data `json:"data,omitempty"`
}

// TrackInfoResponseV1Data ...
type TrackInfoResponseV1Data struct {
	Accepted []TrackInfoResponseV1DataAcceptedItem `json:"accepted,omitempty"`
	Rejected []RegisterResponseV1DataRejectedItem `json:"rejected,omitempty"`
}

// TrackInfoResponseV1DataAcceptedItem ...
type TrackInfoResponseV1DataAcceptedItem struct {
	Number string `json:"number,omitempty"`
	Tag string `json:"tag,omitempty"`
	Track TrackInfoResponseV1DataAcceptedItemTrack `json:"track,omitempty"`
}

// Legacy v1 compact tracking structure.
type TrackInfoResponseV1DataAcceptedItemTrack struct {
	W1 int64 `json:"w1,omitempty"`
	W2 int64 `json:"w2,omitempty"`
	B int64 `json:"b,omitempty"`
	C int64 `json:"c,omitempty"`
	Z0 EventV1 `json:"z0,omitempty"`
	Z1 []EventV1 `json:"z1,omitempty"`
	Z2 []EventV1 `json:"z2,omitempty"`
	Z9 []EventV1 `json:"z9,omitempty"`
	Ygt1 int64 `json:"ygt1,omitempty"`
	Ygt2 int64 `json:"ygt2,omitempty"`
	Ygt9 int64 `json:"ygt9,omitempty"`
	Ylt1 string `json:"ylt1,omitempty"`
	Ylt2 string `json:"ylt2,omitempty"`
	Ylt9 string `json:"ylt9,omitempty"`
	Is1 int64 `json:"is1,omitempty"`
	Is2 int64 `json:"is2,omitempty"`
	Ln1 string `json:"ln1,omitempty"`
	Ln2 string `json:"ln2,omitempty"`
	Ln9 string `json:"ln9,omitempty"`
	Hs int64 `json:"hs,omitempty"`
	E TrackInfoResponseV1DataAcceptedItemTrackE `json:"e,omitempty"`
	F int64 `json:"f,omitempty"`
	Yt string `json:"yt,omitempty"`
	Zex TrackInfoResponseV1DataAcceptedItemTrackZex `json:"zex,omitempty"`
}

// Legacy v1 compact tracking event object.
type EventV1 struct {
	A string `json:"a,omitempty"`
	B string `json:"b,omitempty"`
	C string `json:"c,omitempty"`
	D string `json:"d,omitempty"`
	Z string `json:"z,omitempty"`
}

// Legacy integer package status (0=NotFound, 10=InTransit, 20=Expired, 30=PickUp, 35=Undelivered, 40=Delivered, 50=Alert).
type TrackInfoResponseV1DataAcceptedItemTrackE int64

const (
	TrackInfoResponseV1DataAcceptedItemTrackE0 TrackInfoResponseV1DataAcceptedItemTrackE = 0
	TrackInfoResponseV1DataAcceptedItemTrackE10 TrackInfoResponseV1DataAcceptedItemTrackE = 10
	TrackInfoResponseV1DataAcceptedItemTrackE20 TrackInfoResponseV1DataAcceptedItemTrackE = 20
	TrackInfoResponseV1DataAcceptedItemTrackE30 TrackInfoResponseV1DataAcceptedItemTrackE = 30
	TrackInfoResponseV1DataAcceptedItemTrackE35 TrackInfoResponseV1DataAcceptedItemTrackE = 35
	TrackInfoResponseV1DataAcceptedItemTrackE40 TrackInfoResponseV1DataAcceptedItemTrackE = 40
	TrackInfoResponseV1DataAcceptedItemTrackE50 TrackInfoResponseV1DataAcceptedItemTrackE = 50
)

// Tracking information extension.
type TrackInfoResponseV1DataAcceptedItemTrackZex struct {
	TrC int64 `json:"trC,omitempty"`
	TrN string `json:"trN,omitempty"`
}

// TrackListQueryV1 ...
type TrackListQueryV1 struct {
	Number string `json:"number,omitempty"`
	Carrier int64 `json:"carrier,omitempty"`
	RegisterTimeFrom string `json:"register_time_from,omitempty"`
	RegisterTimeTo string `json:"register_time_to,omitempty"`
	TrackingTimeFrom string `json:"tracking_time_from,omitempty"`
	TrackingTimeTo string `json:"tracking_time_to,omitempty"`
	PushTimeFrom string `json:"push_time_from,omitempty"`
	PushTimeTo string `json:"push_time_to,omitempty"`
	PushState TrackListQueryV1PushState `json:"push_state,omitempty"`
	StopTimeFrom string `json:"stop_time_from,omitempty"`
	StopTimeTo string `json:"stop_time_to,omitempty"`
	PackageState TrackInfoResponseV1DataAcceptedItemTrackE `json:"package_state,omitempty"`
	TrackingState TrackListQueryV1TrackingState `json:"tracking_state,omitempty"`
	PageNo int64 `json:"page_no,omitempty"`
}

// Push status: 0 = Not pushed, 1 = Success, 2 = Failure.
type TrackListQueryV1PushState int64

const (
	TrackListQueryV1PushState0 TrackListQueryV1PushState = 0
	TrackListQueryV1PushState1 TrackListQueryV1PushState = 1
	TrackListQueryV1PushState2 TrackListQueryV1PushState = 2
)

// Tracking status: 1 = Automatic tracking, 0 = Tracking stopped.
type TrackListQueryV1TrackingState int64

const (
	TrackListQueryV1TrackingState0 TrackListQueryV1TrackingState = 0
	TrackListQueryV1TrackingState1 TrackListQueryV1TrackingState = 1
)

// TrackListResponseV1 ...
type TrackListResponseV1 struct {
	Code int64 `json:"code,omitempty"`
	Data TrackListResponseV1Data `json:"data,omitempty"`
}

// TrackListResponseV1Data ...
type TrackListResponseV1Data struct {
	Accepted []TrackListResponseV1DataAcceptedItem `json:"accepted,omitempty"`
	Errors []ErrorDetailV1 `json:"errors,omitempty"`
}

// TrackListResponseV1DataAcceptedItem ...
type TrackListResponseV1DataAcceptedItem struct {
	Number string `json:"number,omitempty"`
	W1 int64 `json:"w1,omitempty"`
	W2 int64 `json:"w2,omitempty"`
	B int64 `json:"b,omitempty"`
	C int64 `json:"c,omitempty"`
	E int64 `json:"e,omitempty"`
	Rt string `json:"rt,omitempty"`
	Tt string `json:"tt,omitempty"`
	Pt string `json:"pt,omitempty"`
	Ps int64 `json:"ps,omitempty"`
	St string `json:"st,omitempty"`
	Sr int64 `json:"sr,omitempty"`
	Ir bool `json:"ir,omitempty"`
	Ts bool `json:"ts,omitempty"`
	Mc int64 `json:"mc,omitempty"`
	Tag string `json:"tag,omitempty"`
}

// BatchResponseV1 ...
type BatchResponseV1 struct {
	Code int64 `json:"code,omitempty"`
	Data BatchResponseV1Data `json:"data,omitempty"`
}

// BatchResponseV1Data ...
type BatchResponseV1Data struct {
	Accepted []TrackNumberRefV1 `json:"accepted,omitempty"`
	Rejected []RegisterResponseV1DataRejectedItem `json:"rejected,omitempty"`
}

// ChangeCarrierItemV1 ...
type ChangeCarrierItemV1 struct {
	Number string `json:"number"`
	CarrierOld int64 `json:"carrier_old,omitempty"`
	CarrierNew int64 `json:"carrier_new"`
	FinalCarrierOld int64 `json:"final_carrier_old,omitempty"`
	FinalCarrierNew int64 `json:"final_carrier_new,omitempty"`
}

// ChangeInfoItemV1 ...
type ChangeInfoItemV1 struct {
	Number string `json:"number"`
	Carrier int64 `json:"carrier,omitempty"`
	Items ChangeInfoItemV1Items `json:"items"`
}

// Data items to update (tag and param).
type ChangeInfoItemV1Items struct {
	Tag string `json:"tag,omitempty"`
	Param string `json:"param,omitempty"`
}

// DeleteTrackItemV1 ...
type DeleteTrackItemV1 struct {
	Number string `json:"number"`
	Carrier int64 `json:"carrier"`
}
