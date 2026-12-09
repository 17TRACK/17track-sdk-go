package api17track

// RegisterItem ...
type RegisterItem struct {
	Number string `json:"number"`
	Lang string `json:"lang,omitempty"`
	TranslationMode RegisterItemTranslationMode `json:"translation_mode,omitempty"`
	Email string `json:"email,omitempty"`
	OrderNo string `json:"order_no,omitempty"`
	OrderTime string `json:"order_time,omitempty"`
	Carrier int64 `json:"carrier,omitempty"`
	FinalCarrier int64 `json:"final_carrier,omitempty"`
	AutoDetection bool `json:"auto_detection,omitempty"`
	OriginCountry string `json:"origin_country,omitempty"`
	ShipDate string `json:"ship_date,omitempty"`
	DestinationPostalCode string `json:"destination_postal_code,omitempty"`
	DestinationCountry string `json:"destination_country,omitempty"`
	DestinationCity string `json:"destination_city,omitempty"`
	Shipper string `json:"shipper,omitempty"`
	Consignee string `json:"consignee,omitempty"`
	PhoneNumberLast4 string `json:"phone_number_last_4,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	CpfOrCnpj string `json:"cpf_or_cnpj,omitempty"`
	SpecialTrackingInfo SpecialTrackingInfo `json:"special_tracking_info,omitempty"`
	Tag string `json:"tag,omitempty"`
	Remark string `json:"remark,omitempty"`
}

// Fallback behavior when lang is not officially supported by the carrier: Denied (fail registration), UseDefaultLang (default, use carrier default language), or UseThirdPartyServices (use 3rd-party translation; consumes 1 extra quota upon first successful translation per number and language).
type RegisterItemTranslationMode string

const (
	RegisterItemTranslationModeDenied RegisterItemTranslationMode = "Denied"
	RegisterItemTranslationModeUseDefaultLang RegisterItemTranslationMode = "UseDefaultLang"
	RegisterItemTranslationModeUseThirdPartyServices RegisterItemTranslationMode = "UseThirdPartyServices"
)

// Carrier-specific query channel selector and value required by certain carriers with multiple lookup modes.
type SpecialTrackingInfo struct {
	NumberType string `json:"number_type,omitempty"`
	Parameter string `json:"parameter,omitempty"`
}

// RegisterResponse ...
type RegisterResponse struct {
	Code int64 `json:"code"`
	Data RegisterResponseData `json:"data"`
}

// RegisterResponseData ...
type RegisterResponseData struct {
	Accepted []AcceptedItem `json:"accepted,omitempty"`
	Rejected []RejectedItem `json:"rejected,omitempty"`
}

// AcceptedItem ...
type AcceptedItem struct {
	Origin int64 `json:"origin,omitempty"`
	Number string `json:"number,omitempty"`
	Carrier int64 `json:"carrier,omitempty"`
	Tag string `json:"tag,omitempty"`
	Email string `json:"email,omitempty"`
	Lang string `json:"lang,omitempty"`
}

// RejectedItem ...
type RejectedItem struct {
	Number string `json:"number,omitempty"`
	Carrier int64 `json:"carrier,omitempty"`
	Error ErrorDetail `json:"error,omitempty"`
}

// ErrorDetail ...
type ErrorDetail struct {
	Code int64 `json:"code"`
	Message string `json:"message"`
}

// TrackNumberRef ...
type TrackNumberRef struct {
	Number string `json:"number"`
	Carrier int64 `json:"carrier,omitempty"`
}

// TrackInfoResponse ...
type TrackInfoResponse struct {
	Code int64 `json:"code"`
	Data TrackInfoResponseData `json:"data"`
}

// TrackInfoResponseData ...
type TrackInfoResponseData struct {
	Accepted []TrackInfoDetail `json:"accepted,omitempty"`
	Rejected []RejectedItem `json:"rejected,omitempty"`
}

// TrackInfoDetail ...
type TrackInfoDetail struct {
	Number string `json:"number,omitempty"`
	Carrier int64 `json:"carrier,omitempty"`
	Param string `json:"param,omitempty"`
	Lang string `json:"lang,omitempty"`
	OriginCountry string `json:"origin_country,omitempty"`
	ShipDate string `json:"ship_date,omitempty"`
	DestinationPostalCode string `json:"destination_postal_code,omitempty"`
	DestinationCountry string `json:"destination_country,omitempty"`
	DestinationCity string `json:"destination_city,omitempty"`
	Shipper string `json:"shipper,omitempty"`
	Consignee string `json:"consignee,omitempty"`
	PhoneNumberLast4 string `json:"phone_number_last_4,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	CpfOrCnpj string `json:"cpf_or_cnpj,omitempty"`
	SpecialTrackingInfo SpecialTrackingInfo `json:"special_tracking_info,omitempty"`
	Tag string `json:"tag,omitempty"`
	TrackInfo TrackInfoDetailTrackInfo `json:"track_info,omitempty"`
}

// Normalized shipment tracking payload.
type TrackInfoDetailTrackInfo struct {
	ShippingInfo ShippingInfo `json:"shipping_info,omitempty"`
	LatestStatus LatestStatus `json:"latest_status,omitempty"`
	LatestEvent TrackEvent `json:"latest_event,omitempty"`
	TimeMetrics TimeMetrics `json:"time_metrics,omitempty"`
	Milestone []MilestoneItem `json:"milestone,omitempty"`
	MiscInfo MiscInfo `json:"misc_info,omitempty"`
	Tracking TrackInfoDetailTrackInfoTracking `json:"tracking,omitempty"`
}

// Origin and destination location details.
type ShippingInfo struct {
	ShipperAddress AddressInfo `json:"shipper_address,omitempty"`
	RecipientAddress AddressInfo `json:"recipient_address,omitempty"`
}

// AddressInfo ...
type AddressInfo struct {
	Country string `json:"country,omitempty"`
	State string `json:"state,omitempty"`
	City string `json:"city,omitempty"`
	Street string `json:"street,omitempty"`
	PostalCode string `json:"postal_code,omitempty"`
	Coordinates GeoCoordinates `json:"coordinates,omitempty"`
}

// GeoCoordinates ...
type GeoCoordinates struct {
	Longitude string `json:"longitude,omitempty"`
	Latitude string `json:"latitude,omitempty"`
}

// Latest standardized package status and sub-status.
type LatestStatus struct {
	Status LatestStatusStatus `json:"status,omitempty"`
	SubStatus LatestStatusSubStatus `json:"sub_status,omitempty"`
	SubStatusDescr string `json:"sub_status_descr,omitempty"`
}

// Standardized main package status (9 enum values).
type LatestStatusStatus string

const (
	LatestStatusStatusNotFound LatestStatusStatus = "NotFound"
	LatestStatusStatusInfoReceived LatestStatusStatus = "InfoReceived"
	LatestStatusStatusInTransit LatestStatusStatus = "InTransit"
	LatestStatusStatusExpired LatestStatusStatus = "Expired"
	LatestStatusStatusAvailableForPickup LatestStatusStatus = "AvailableForPickup"
	LatestStatusStatusOutForDelivery LatestStatusStatus = "OutForDelivery"
	LatestStatusStatusDeliveryFailure LatestStatusStatus = "DeliveryFailure"
	LatestStatusStatusDelivered LatestStatusStatus = "Delivered"
	LatestStatusStatusException LatestStatusStatus = "Exception"
)

// Granular package sub-status explaining the current main status.
type LatestStatusSubStatus string

const (
	LatestStatusSubStatusNotFoundOther LatestStatusSubStatus = "NotFound_Other"
	LatestStatusSubStatusNotFoundInvalidCode LatestStatusSubStatus = "NotFound_InvalidCode"
	LatestStatusSubStatusInfoReceived LatestStatusSubStatus = "InfoReceived"
	LatestStatusSubStatusInTransitPickedUp LatestStatusSubStatus = "InTransit_PickedUp"
	LatestStatusSubStatusInTransitOther LatestStatusSubStatus = "InTransit_Other"
	LatestStatusSubStatusInTransitDeparture LatestStatusSubStatus = "InTransit_Departure"
	LatestStatusSubStatusInTransitArrival LatestStatusSubStatus = "InTransit_Arrival"
	LatestStatusSubStatusInTransitCustomsProcessing LatestStatusSubStatus = "InTransit_CustomsProcessing"
	LatestStatusSubStatusInTransitCustomsReleased LatestStatusSubStatus = "InTransit_CustomsReleased"
	LatestStatusSubStatusInTransitCustomsRequiringInformation LatestStatusSubStatus = "InTransit_CustomsRequiringInformation"
	LatestStatusSubStatusExpiredOther LatestStatusSubStatus = "Expired_Other"
	LatestStatusSubStatusAvailableForPickupOther LatestStatusSubStatus = "AvailableForPickup_Other"
	LatestStatusSubStatusOutForDeliveryOther LatestStatusSubStatus = "OutForDelivery_Other"
	LatestStatusSubStatusDeliveryFailureOther LatestStatusSubStatus = "DeliveryFailure_Other"
	LatestStatusSubStatusDeliveryFailureNoBody LatestStatusSubStatus = "DeliveryFailure_NoBody"
	LatestStatusSubStatusDeliveryFailureSecurity LatestStatusSubStatus = "DeliveryFailure_Security"
	LatestStatusSubStatusDeliveryFailureRejected LatestStatusSubStatus = "DeliveryFailure_Rejected"
	LatestStatusSubStatusDeliveryFailureInvalidAddress LatestStatusSubStatus = "DeliveryFailure_InvalidAddress"
	LatestStatusSubStatusDeliveredOther LatestStatusSubStatus = "Delivered_Other"
	LatestStatusSubStatusExceptionOther LatestStatusSubStatus = "Exception_Other"
	LatestStatusSubStatusExceptionReturning LatestStatusSubStatus = "Exception_Returning"
	LatestStatusSubStatusExceptionReturned LatestStatusSubStatus = "Exception_Returned"
	LatestStatusSubStatusExceptionNoBody LatestStatusSubStatus = "Exception_NoBody"
	LatestStatusSubStatusExceptionSecurity LatestStatusSubStatus = "Exception_Security"
	LatestStatusSubStatusExceptionDamage LatestStatusSubStatus = "Exception_Damage"
	LatestStatusSubStatusExceptionRejected LatestStatusSubStatus = "Exception_Rejected"
	LatestStatusSubStatusExceptionDelayed LatestStatusSubStatus = "Exception_Delayed"
	LatestStatusSubStatusExceptionLost LatestStatusSubStatus = "Exception_Lost"
	LatestStatusSubStatusExceptionDestroyed LatestStatusSubStatus = "Exception_Destroyed"
	LatestStatusSubStatusExceptionCancel LatestStatusSubStatus = "Exception_Cancel"
)

// Single carrier tracking event.
type TrackEvent struct {
	TimeIso string `json:"time_iso,omitempty"`
	TimeUtc string `json:"time_utc,omitempty"`
	TimeRaw TimeRaw `json:"time_raw,omitempty"`
	Description string `json:"description,omitempty"`
	DescriptionTranslation DescriptionTranslation `json:"description_translation,omitempty"`
	Location string `json:"location,omitempty"`
	Stage string `json:"stage,omitempty"`
	SubStatus string `json:"sub_status,omitempty"`
	Address AddressInfo `json:"address,omitempty"`
}

// Original un-normalized date, time, and timezone provided by the carrier.
type TimeRaw struct {
	Date string `json:"date,omitempty"`
	Time string `json:"time,omitempty"`
	Timezone string `json:"timezone,omitempty"`
}

// Translated event description node.
type DescriptionTranslation struct {
	Lang string `json:"lang,omitempty"`
	Description string `json:"description,omitempty"`
}

// Transit timeliness metrics and estimated delivery window.
type TimeMetrics struct {
	DaysAfterOrder int64 `json:"days_after_order,omitempty"`
	DaysOfTransit int64 `json:"days_of_transit,omitempty"`
	DaysOfTransitDone int64 `json:"days_of_transit_done,omitempty"`
	DaysAfterLastUpdate int64 `json:"days_after_last_update,omitempty"`
	EstimatedDeliveryDate EstimatedDeliveryDate `json:"estimated_delivery_date,omitempty"`
}

// Estimated delivery date window.
type EstimatedDeliveryDate struct {
	Source string `json:"source,omitempty"`
	From string `json:"from,omitempty"`
	To string `json:"to,omitempty"`
}

// Key shipping lifecycle milestone node.
type MilestoneItem struct {
	KeyStage MilestoneItemKeyStage `json:"key_stage,omitempty"`
	TimeIso string `json:"time_iso,omitempty"`
	TimeUtc string `json:"time_utc,omitempty"`
	TimeRaw TimeRaw `json:"time_raw,omitempty"`
}

// Milestone stage name (InfoReceived, PickedUp, Departure, Arrival, AvailableForPickup, OutForDelivery, Delivered, Returning, Returned).
type MilestoneItemKeyStage string

const (
	MilestoneItemKeyStageInfoReceived MilestoneItemKeyStage = "InfoReceived"
	MilestoneItemKeyStagePickedUp MilestoneItemKeyStage = "PickedUp"
	MilestoneItemKeyStageDeparture MilestoneItemKeyStage = "Departure"
	MilestoneItemKeyStageArrival MilestoneItemKeyStage = "Arrival"
	MilestoneItemKeyStageAvailableForPickup MilestoneItemKeyStage = "AvailableForPickup"
	MilestoneItemKeyStageOutForDelivery MilestoneItemKeyStage = "OutForDelivery"
	MilestoneItemKeyStageDelivered MilestoneItemKeyStage = "Delivered"
	MilestoneItemKeyStageReturning MilestoneItemKeyStage = "Returning"
	MilestoneItemKeyStageReturned MilestoneItemKeyStage = "Returned"
)

// Supplementary physical parcel metadata and last-mile carrier references.
type MiscInfo struct {
	RiskFactor int64 `json:"risk_factor,omitempty"`
	ServiceType string `json:"service_type,omitempty"`
	WeightRaw string `json:"weight_raw,omitempty"`
	WeightKg string `json:"weight_kg,omitempty"`
	Pieces string `json:"pieces,omitempty"`
	Dimensions string `json:"dimensions,omitempty"`
	CustomerNumber string `json:"customer_number,omitempty"`
	ReferenceNumber string `json:"reference_number,omitempty"`
	LocalNumber string `json:"local_number,omitempty"`
	LocalProvider string `json:"local_provider,omitempty"`
	LocalKey int64 `json:"local_key,omitempty"`
}

// Carrier-level tracking records and event histories.
type TrackInfoDetailTrackInfoTracking struct {
	ProvidersHash int64 `json:"providers_hash,omitempty"`
	Providers []ProviderTracking `json:"providers,omitempty"`
}

// Carrier-specific tracking channel and event timeline.
type ProviderTracking struct {
	Provider ProviderMeta `json:"provider,omitempty"`
	ServiceType string `json:"service_type,omitempty"`
	LatestSyncStatus ProviderTrackingLatestSyncStatus `json:"latest_sync_status,omitempty"`
	LatestSyncTime string `json:"latest_sync_time,omitempty"`
	ProviderLang string `json:"provider_lang,omitempty"`
	ProviderTips string `json:"provider_tips,omitempty"`
	EventsHash int64 `json:"events_hash,omitempty"`
	Events []TrackEvent `json:"events,omitempty"`
}

// Carrier metadata.
type ProviderMeta struct {
	Key int64 `json:"key,omitempty"`
	Name string `json:"name,omitempty"`
	Alias string `json:"alias,omitempty"`
	Tel string `json:"tel,omitempty"`
	Homepage string `json:"homepage,omitempty"`
	Country string `json:"country,omitempty"`
}

// Latest data synchronization status with the carrier (Success or Failure).
type ProviderTrackingLatestSyncStatus string

const (
	ProviderTrackingLatestSyncStatusSuccess ProviderTrackingLatestSyncStatus = "Success"
	ProviderTrackingLatestSyncStatusFailure ProviderTrackingLatestSyncStatus = "Failure"
)

// RealTimeTrackItem ...
type RealTimeTrackItem struct {
	Number string `json:"number"`
	Carrier int64 `json:"carrier,omitempty"`
	FinalCarrier int64 `json:"final_carrier,omitempty"`
	OriginCountry string `json:"origin_country,omitempty"`
	ShipDate string `json:"ship_date,omitempty"`
	DestinationPostalCode string `json:"destination_postal_code,omitempty"`
	DestinationCountry string `json:"destination_country,omitempty"`
	DestinationCity string `json:"destination_city,omitempty"`
	Shipper string `json:"shipper,omitempty"`
	Consignee string `json:"consignee,omitempty"`
	PhoneNumberLast4 string `json:"phone_number_last_4,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	CpfOrCnpj string `json:"cpf_or_cnpj,omitempty"`
	SpecialTrackingInfo SpecialTrackingInfo `json:"special_tracking_info,omitempty"`
	CacheLevel int32 `json:"cacheLevel,omitempty"`
}

// TrackListQuery ...
type TrackListQuery struct {
	Number string `json:"number,omitempty"`
	Carrier int64 `json:"carrier,omitempty"`
	DataOrigin TrackListQueryDataOrigin `json:"data_origin,omitempty"`
	PackageStatus LatestStatusStatus `json:"package_status,omitempty"`
	RegisterTimeFrom string `json:"register_time_from,omitempty"`
	RegisterTimeTo string `json:"register_time_to,omitempty"`
	TrackingStatus TrackListQueryTrackingStatus `json:"tracking_status,omitempty"`
	SyncStatus bool `json:"sync_status,omitempty"`
	TrackTimeFrom string `json:"track_time_from,omitempty"`
	TrackTimeTo string `json:"track_time_to,omitempty"`
	PushTimeFrom string `json:"push_time_from,omitempty"`
	PushTimeTo string `json:"push_time_to,omitempty"`
	PushStatus TrackListQueryPushStatus `json:"push_status,omitempty"`
	PushStatusCode int64 `json:"push_status_code,omitempty"`
	StopTrackTimeFrom string `json:"stop_track_time_from,omitempty"`
	StopTrackTimeTo string `json:"stop_track_time_to,omitempty"`
	PageNo int64 `json:"page_no,omitempty"`
	OrderBy TrackListQueryOrderBy `json:"order_by,omitempty"`
}

// Filter by upload source (Api, Manual, or Import).
type TrackListQueryDataOrigin string

const (
	TrackListQueryDataOriginAPI TrackListQueryDataOrigin = "Api"
	TrackListQueryDataOriginManual TrackListQueryDataOrigin = "Manual"
	TrackListQueryDataOriginImport TrackListQueryDataOrigin = "Import"
)

// Filter by automatic tracking state (Tracking or Stopped).
type TrackListQueryTrackingStatus string

const (
	TrackListQueryTrackingStatusTracking TrackListQueryTrackingStatus = "Tracking"
	TrackListQueryTrackingStatusStopped TrackListQueryTrackingStatus = "Stopped"
)

// Filter by webhook push status (NotPushed, Success, or Failure).
type TrackListQueryPushStatus string

const (
	TrackListQueryPushStatusNotPushed TrackListQueryPushStatus = "NotPushed"
	TrackListQueryPushStatusSuccess TrackListQueryPushStatus = "Success"
	TrackListQueryPushStatusFailure TrackListQueryPushStatus = "Failure"
)

// Sort order for returned tracking records.
type TrackListQueryOrderBy string

const (
	TrackListQueryOrderByRegisterTimeAsc TrackListQueryOrderBy = "RegisterTimeAsc"
	TrackListQueryOrderByRegisterTimeDesc TrackListQueryOrderBy = "RegisterTimeDesc"
	TrackListQueryOrderByPushTimeAsc TrackListQueryOrderBy = "PushTimeAsc"
	TrackListQueryOrderByPushTimeDesc TrackListQueryOrderBy = "PushTimeDesc"
	TrackListQueryOrderByTrackTimeAsc TrackListQueryOrderBy = "TrackTimeAsc"
	TrackListQueryOrderByTrackTimeDesc TrackListQueryOrderBy = "TrackTimeDesc"
)

// TrackListResponse ...
type TrackListResponse struct {
	Page TrackListResponsePage `json:"page,omitempty"`
	Code int64 `json:"code"`
	Data TrackListResponseData `json:"data"`
}

// Pagination metadata.
type TrackListResponsePage struct {
	DataTotal int64 `json:"data_total,omitempty"`
	PageTotal int64 `json:"page_total,omitempty"`
	PageNo int64 `json:"page_no,omitempty"`
	PageSize int64 `json:"page_size,omitempty"`
}

// TrackListResponseData ...
type TrackListResponseData struct {
	Accepted []TrackListItem `json:"accepted,omitempty"`
}

// TrackListItem ...
type TrackListItem struct {
	Number string `json:"number,omitempty"`
	Param string `json:"param,omitempty"`
	ParamType TrackListItemParamType `json:"param_type,omitempty"`
	OriginCountry string `json:"origin_country,omitempty"`
	ShipDate string `json:"ship_date,omitempty"`
	DestinationPostalCode string `json:"destination_postal_code,omitempty"`
	DestinationCountry string `json:"destination_country,omitempty"`
	DestinationCity string `json:"destination_city,omitempty"`
	Shipper string `json:"shipper,omitempty"`
	Consignee string `json:"consignee,omitempty"`
	PhoneNumberLast4 string `json:"phone_number_last_4,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	CpfOrCnpj string `json:"cpf_or_cnpj,omitempty"`
	SpecialTrackingInfo SpecialTrackingInfo `json:"special_tracking_info,omitempty"`
	DataOrigin TrackListQueryDataOrigin `json:"data_origin,omitempty"`
	Carrier int64 `json:"carrier,omitempty"`
	FinalCarrier int64 `json:"final_carrier,omitempty"`
	PackageStatus LatestStatusStatus `json:"package_status,omitempty"`
	ShippingCountry string `json:"shipping_country,omitempty"`
	RecipientCountry string `json:"recipient_country,omitempty"`
	RegisterTime string `json:"register_time,omitempty"`
	TrackingStatus TrackListQueryTrackingStatus `json:"tracking_status,omitempty"`
	SyncStatus bool `json:"sync_status,omitempty"`
	TrackTime string `json:"track_time,omitempty"`
	PushTime string `json:"push_time,omitempty"`
	PushStatus TrackListQueryPushStatus `json:"push_status,omitempty"`
	PushStatusCode int64 `json:"push_status_code,omitempty"`
	StopTrackTime string `json:"stop_track_time,omitempty"`
	StopTrackReason TrackListItemStopTrackReason `json:"stop_track_reason,omitempty"`
	IsRetracked bool `json:"is_retracked,omitempty"`
	CarrierChangeCount int64 `json:"carrier_change_count,omitempty"`
	Tag string `json:"tag,omitempty"`
	OrderNo string `json:"order_no,omitempty"`
	OrderTime string `json:"order_time,omitempty"`
	Email string `json:"email,omitempty"`
	Lang string `json:"lang,omitempty"`
	Remark string `json:"remark,omitempty"`
	LatestEventTime string `json:"latest_event_time,omitempty"`
	LatestEventInfo string `json:"latest_event_info,omitempty"`
	DaysAfterOrder int64 `json:"days_after_order,omitempty"`
	DaysAfterLastUpdate int64 `json:"days_after_last_update,omitempty"`
	DaysOfTransit int64 `json:"days_of_transit,omitempty"`
	DaysOfTransitDone int64 `json:"days_of_transit_done,omitempty"`
	DelieveryTime string `json:"delievery_time,omitempty"`
	PickupTime string `json:"pickup_time,omitempty"`
}

// Type of legacy additional tracking parameter.
type TrackListItemParamType string

const (
	TrackListItemParamTypeNone TrackListItemParamType = "None"
	TrackListItemParamTypePostalCode TrackListItemParamType = "PostalCode"
	TrackListItemParamTypePhoneLast4Digits TrackListItemParamType = "PhoneLast4Digits"
	TrackListItemParamTypeCountryPostalCode TrackListItemParamType = "CountryPostalCode"
	TrackListItemParamTypeOriginOffice TrackListItemParamType = "OriginOffice"
	TrackListItemParamTypeClient TrackListItemParamType = "Client"
)

// Reason automatic tracking stopped (Expired, ByRequest, or InvalidCarrier).
type TrackListItemStopTrackReason string

const (
	TrackListItemStopTrackReasonExpired TrackListItemStopTrackReason = "Expired"
	TrackListItemStopTrackReasonByRequest TrackListItemStopTrackReason = "ByRequest"
	TrackListItemStopTrackReasonInvalidCarrier TrackListItemStopTrackReason = "InvalidCarrier"
)

// BatchOperationResponse ...
type BatchOperationResponse struct {
	Code int64 `json:"code"`
	Data BatchOperationResponseData `json:"data"`
}

// BatchOperationResponseData ...
type BatchOperationResponseData struct {
	Accepted []TrackNumberRef `json:"accepted,omitempty"`
	Rejected []RejectedItem `json:"rejected,omitempty"`
}

// ChangeCarrierItem ...
type ChangeCarrierItem struct {
	Number string `json:"number"`
	CarrierOld int64 `json:"carrier_old,omitempty"`
	CarrierNew int64 `json:"carrier_new"`
	FinalCarrierOld int64 `json:"final_carrier_old,omitempty"`
	FinalCarrierNew int64 `json:"final_carrier_new,omitempty"`
}

// ChangeCarrierResponse ...
type ChangeCarrierResponse struct {
	Code int64 `json:"code"`
	Data ChangeCarrierResponseData `json:"data"`
}

// ChangeCarrierResponseData ...
type ChangeCarrierResponseData struct {
	Accepted []ChangeCarrierAcceptedItem `json:"accepted,omitempty"`
	Rejected []RejectedItem `json:"rejected,omitempty"`
}

// ChangeCarrierAcceptedItem ...
type ChangeCarrierAcceptedItem struct {
	Number string `json:"number,omitempty"`
	Carrier int64 `json:"carrier,omitempty"`
	FinalCarrier int64 `json:"final_carrier,omitempty"`
}

// ChangeInfoItem ...
type ChangeInfoItem struct {
	Number string `json:"number"`
	Carrier int64 `json:"carrier,omitempty"`
	Items ChangeInfoFields `json:"items"`
}

// Set of supplementary fields to update on a registered shipment.
type ChangeInfoFields struct {
	Tag string `json:"tag,omitempty"`
	OriginCountry string `json:"origin_country,omitempty"`
	ShipDate string `json:"ship_date,omitempty"`
	DestinationPostalCode string `json:"destination_postal_code,omitempty"`
	DestinationCountry string `json:"destination_country,omitempty"`
	DestinationCity string `json:"destination_city,omitempty"`
	Shipper string `json:"shipper,omitempty"`
	Consignee string `json:"consignee,omitempty"`
	PhoneNumberLast4 string `json:"phone_number_last_4,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	CpfOrCnpj string `json:"cpf_or_cnpj,omitempty"`
	SpecialTrackingInfo SpecialTrackingInfo `json:"special_tracking_info,omitempty"`
	Lang string `json:"lang,omitempty"`
	TranslationMode RegisterItemTranslationMode `json:"translation_mode,omitempty"`
	Remark string `json:"remark,omitempty"`
	OrderNo string `json:"order_no,omitempty"`
	OrderTime string `json:"order_time,omitempty"`
}

// QuotaResponse ...
type QuotaResponse struct {
	Code int64 `json:"code"`
	Data QuotaResponseData `json:"data"`
}

// QuotaResponseData ...
type QuotaResponseData struct {
	QuotaTotal int64 `json:"quota_total,omitempty"`
	QuotaUsed int64 `json:"quota_used,omitempty"`
	QuotaRemain int64 `json:"quota_remain,omitempty"`
	TodayUsed int64 `json:"today_used,omitempty"`
	MaxTrackDaily int64 `json:"max_track_daily,omitempty"`
	FreeEmailQuota int64 `json:"free_email_quota,omitempty"`
	FreeEmailQuotaused int64 `json:"free_email_quotaused,omitempty"`
}

// AwbRegisterItem ...
type AwbRegisterItem struct {
	Number string `json:"number"`
	Tag string `json:"tag,omitempty"`
}

// AwbBatchResponse ...
type AwbBatchResponse struct {
	Code int64 `json:"code"`
	Data AwbBatchResponseData `json:"data"`
}

// AwbBatchResponseData ...
type AwbBatchResponseData struct {
	Accepted []AwbAcceptedItem `json:"accepted,omitempty"`
	Rejected []AwbRejectedItem `json:"rejected,omitempty"`
}

// AwbAcceptedItem ...
type AwbAcceptedItem struct {
	Number string `json:"number,omitempty"`
	Tag string `json:"tag,omitempty"`
}

// AwbRejectedItem ...
type AwbRejectedItem struct {
	Number string `json:"number,omitempty"`
	Error AwbErrorDetail `json:"error,omitempty"`
}

// AwbErrorDetail ...
type AwbErrorDetail struct {
	Code int64 `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// AwbTrackListQuery ...
type AwbTrackListQuery struct {
	Number string `json:"number,omitempty"`
	Icao string `json:"icao,omitempty"`
	RegisterTimeFrom string `json:"register_time_from,omitempty"`
	RegisterTimeTo string `json:"register_time_to,omitempty"`
	TrackTimeFrom string `json:"track_time_from,omitempty"`
	TrackTimeTo string `json:"track_time_to,omitempty"`
	TrackingStatus TrackListQueryTrackingStatus `json:"tracking_status,omitempty"`
	PushTimeFrom string `json:"push_time_from,omitempty"`
	PushTimeTo string `json:"push_time_to,omitempty"`
	PushStatus TrackListQueryPushStatus `json:"push_status,omitempty"`
	StopTrackTimeFrom string `json:"stop_track_time_from,omitempty"`
	StopTrackTimeTo string `json:"stop_track_time_to,omitempty"`
	PackageStatus AwbTrackListQueryPackageStatus `json:"package_status,omitempty"`
	OrderBy TrackListQueryOrderBy `json:"order_by,omitempty"`
	PageNo int64 `json:"page_no,omitempty"`
}

// Air Waybill main status (7 enum values).
type AwbTrackListQueryPackageStatus string

const (
	AwbTrackListQueryPackageStatusNotFound AwbTrackListQueryPackageStatus = "NotFound"
	AwbTrackListQueryPackageStatusBooked AwbTrackListQueryPackageStatus = "Booked"
	AwbTrackListQueryPackageStatusReceived AwbTrackListQueryPackageStatus = "Received"
	AwbTrackListQueryPackageStatusInTransit AwbTrackListQueryPackageStatus = "InTransit"
	AwbTrackListQueryPackageStatusArrived AwbTrackListQueryPackageStatus = "Arrived"
	AwbTrackListQueryPackageStatusNotified AwbTrackListQueryPackageStatus = "Notified"
	AwbTrackListQueryPackageStatusDelivered AwbTrackListQueryPackageStatus = "Delivered"
)

// AwbTrackListResponse ...
type AwbTrackListResponse struct {
	Page AwbTrackListResponsePage `json:"page,omitempty"`
	Code int64 `json:"code"`
	Data AwbTrackListResponseData `json:"data"`
}

// AwbTrackListResponsePage ...
type AwbTrackListResponsePage struct {
	DataTotal int64 `json:"data_total,omitempty"`
	PageTotal int64 `json:"page_total,omitempty"`
	PageNo int64 `json:"page_no,omitempty"`
	PageSize int64 `json:"page_size,omitempty"`
}

// AwbTrackListResponseData ...
type AwbTrackListResponseData struct {
	Accepted []AwbTrackListItem `json:"accepted,omitempty"`
}

// AwbTrackListItem ...
type AwbTrackListItem struct {
	Number string `json:"number,omitempty"`
	Icao string `json:"icao,omitempty"`
	Origin string `json:"origin,omitempty"`
	OriginIata string `json:"origin_iata,omitempty"`
	Destination string `json:"destination,omitempty"`
	DestinationIata string `json:"destination_iata,omitempty"`
	Pieces string `json:"pieces,omitempty"`
	Weight string `json:"weight,omitempty"`
	Volume string `json:"volume,omitempty"`
	IsHouseAwb string `json:"is_house_awb,omitempty"`
	RegisterTime string `json:"register_time,omitempty"`
	TrackingStatus TrackListQueryTrackingStatus `json:"tracking_status,omitempty"`
	PackageStatus AwbTrackListQueryPackageStatus `json:"package_status,omitempty"`
	TrackTime string `json:"track_time,omitempty"`
	PushTime string `json:"push_time,omitempty"`
	PushStatus string `json:"push_status,omitempty"`
	PushStatusCode int64 `json:"push_status_code,omitempty"`
	StopTrackTime string `json:"stop_track_time,omitempty"`
	StopTrackReason TrackListItemStopTrackReason `json:"stop_track_reason,omitempty"`
	IsRetracked bool `json:"is_retracked,omitempty"`
	Tag string `json:"tag,omitempty"`
}

// AwbNumberRef ...
type AwbNumberRef struct {
	Number string `json:"number"`
}

// AwbTrackInfoResponse ...
type AwbTrackInfoResponse struct {
	Code int64 `json:"code"`
	Data AwbTrackInfoResponseData `json:"data"`
}

// AwbTrackInfoResponseData ...
type AwbTrackInfoResponseData struct {
	Accepted []AwbTrackInfoDetail `json:"accepted,omitempty"`
	Rejected []AwbRejectedItem `json:"rejected,omitempty"`
}

// AwbTrackInfoDetail ...
type AwbTrackInfoDetail struct {
	Number string `json:"number,omitempty"`
	Carrier int64 `json:"carrier,omitempty"`
	Icao string `json:"icao,omitempty"`
	Tag string `json:"tag,omitempty"`
	TrackInfo AwbTrackInfoDetailTrackInfo `json:"track_info,omitempty"`
}

// AwbTrackInfoDetailTrackInfo ...
type AwbTrackInfoDetailTrackInfo struct {
	Active AwbTrackInfoDetailTrackInfoActive `json:"active,omitempty"`
	Shipment AwbTrackInfoDetailTrackInfoShipment `json:"shipment,omitempty"`
}

// Active flight summary and airport routing.
type AwbTrackInfoDetailTrackInfoActive struct {
	LatestFlight AwbTrackInfoDetailTrackInfoActiveLatestFlight `json:"latest_flight,omitempty"`
	IsHouseAwb bool `json:"is_house_awb,omitempty"`
	FlightRoutes AwbTrackInfoDetailTrackInfoActiveFlightRoutes `json:"flight_routes,omitempty"`
}

// Current or most recent flight leg.
type AwbTrackInfoDetailTrackInfoActiveLatestFlight struct {
	FlightNo string `json:"flight_no,omitempty"`
	Departure AwbFlightTimestamp `json:"departure,omitempty"`
	Arrived AwbFlightTimestamp `json:"arrived,omitempty"`
}

// AwbFlightTimestamp ...
type AwbFlightTimestamp struct {
	DateType AwbFlightTimestampDateType `json:"date_type,omitempty"`
	Date string `json:"date,omitempty"`
}

// Key time type: STD, STA, ETD, ETA, ATD, ATA, UTD, or UTA.
type AwbFlightTimestampDateType string

const (
	AwbFlightTimestampDateTypeStd AwbFlightTimestampDateType = "STD"
	AwbFlightTimestampDateTypeSta AwbFlightTimestampDateType = "STA"
	AwbFlightTimestampDateTypeEtd AwbFlightTimestampDateType = "ETD"
	AwbFlightTimestampDateTypeEta AwbFlightTimestampDateType = "ETA"
	AwbFlightTimestampDateTypeAtd AwbFlightTimestampDateType = "ATD"
	AwbFlightTimestampDateTypeAta AwbFlightTimestampDateType = "ATA"
	AwbFlightTimestampDateTypeUtd AwbFlightTimestampDateType = "UTD"
	AwbFlightTimestampDateTypeUta AwbFlightTimestampDateType = "UTA"
)

// AwbTrackInfoDetailTrackInfoActiveFlightRoutes ...
type AwbTrackInfoDetailTrackInfoActiveFlightRoutes struct {
	AirportRoutes []string `json:"airport_routes,omitempty"`
}

// Full shipment synchronization status, basic AWB info, flight segments, and tracking events.
type AwbTrackInfoDetailTrackInfoShipment struct {
	LatestHash int64 `json:"latest_hash,omitempty"`
	LatestSyncStatus string `json:"latest_sync_status,omitempty"`
	LatestSyncTime string `json:"latest_sync_time,omitempty"`
	LatestStatus AwbTrackInfoDetailTrackInfoShipmentLatestStatus `json:"latest_status,omitempty"`
	AwbInfo AwbBasicInfo `json:"awb_info,omitempty"`
	AwbTransportInfos []AwbTransportLeg `json:"awb_transport_infos,omitempty"`
	AwbTrackingInfos []AwbTrackingEvent `json:"awb_tracking_infos,omitempty"`
}

// AwbTrackInfoDetailTrackInfoShipmentLatestStatus ...
type AwbTrackInfoDetailTrackInfoShipmentLatestStatus struct {
	Status AwbTrackListQueryPackageStatus `json:"status,omitempty"`
}

// Basic Air Waybill metadata.
type AwbBasicInfo struct {
	Name string `json:"name,omitempty"`
	Pieces int64 `json:"pieces,omitempty"`
	Weight string `json:"weight,omitempty"`
	WeightUnit string `json:"weight_unit,omitempty"`
	Volume string `json:"volume,omitempty"`
	VolumeUnit string `json:"volume_unit,omitempty"`
	OriginIata string `json:"origin_iata,omitempty"`
	Origin string `json:"origin,omitempty"`
	DestinationIata string `json:"destination_iata,omitempty"`
	Destination string `json:"destination,omitempty"`
	Shipper string `json:"shipper,omitempty"`
	ShipperPhone string `json:"shipper_phone,omitempty"`
	Consignee string `json:"consignee,omitempty"`
	ConsigneePhone string `json:"consignee_phone,omitempty"`
	Status string `json:"status,omitempty"`
}

// Flight segment schedule and actual timestamps.
type AwbTransportLeg struct {
	FlightNo string `json:"flight_no,omitempty"`
	Std string `json:"std,omitempty"`
	Sta string `json:"sta,omitempty"`
	Etd string `json:"etd,omitempty"`
	Eta string `json:"eta,omitempty"`
	Atd string `json:"atd,omitempty"`
	Ata string `json:"ata,omitempty"`
	Utd string `json:"utd,omitempty"`
	Uta string `json:"uta,omitempty"`
	OriginIata string `json:"origin_iata,omitempty"`
	Origin string `json:"origin,omitempty"`
	DestinationIata string `json:"destination_iata,omitempty"`
	Destination string `json:"destination,omitempty"`
	Pieces int64 `json:"pieces,omitempty"`
	Weight string `json:"weight,omitempty"`
	WeightUnit string `json:"weight_unit,omitempty"`
	Volume string `json:"volume,omitempty"`
	VolumeUnit string `json:"volume_unit,omitempty"`
	Status string `json:"status,omitempty"`
}

// Airline cargo milestone or IATA Cargo-IMP status event.
type AwbTrackingEvent struct {
	FlightNo string `json:"flight_no,omitempty"`
	StatusCode string `json:"status_code,omitempty"`
	Description string `json:"description,omitempty"`
	Date string `json:"date,omitempty"`
	Planned bool `json:"planned,omitempty"`
	Station string `json:"station,omitempty"`
	Pieces int64 `json:"pieces,omitempty"`
	Weight string `json:"weight,omitempty"`
	WeightUnit string `json:"weight_unit,omitempty"`
	Volume string `json:"volume,omitempty"`
	VolumeUnit string `json:"volume_unit,omitempty"`
}
