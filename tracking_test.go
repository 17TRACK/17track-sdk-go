package api17track_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/17track/17track-sdk-go"
	"github.com/17track/17track-sdk-go/internal/requestconfig"
	"github.com/17track/17track-sdk-go/internal/testutil"
	"github.com/17track/17track-sdk-go/option"
	"github.com/17track/17track-sdk-go/packages/param"
)

func TestTrackingListWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := api17track.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Tracking.List(
		context.TODO(),
		api17track.TrackingListParams{
			Number: param.NewOpt[string]("x"),
			Carrier: param.NewOpt[int64](0),
			RegisterTimeFrom: param.NewOpt[string]("x"),
			RegisterTimeTo: param.NewOpt[string]("x"),
			TrackingTimeFrom: param.NewOpt[string]("x"),
			TrackingTimeTo: param.NewOpt[string]("x"),
			PushTimeFrom: param.NewOpt[string]("x"),
			PushTimeTo: param.NewOpt[string]("x"),
			PushState: api17track.TrackListQueryV1PushState0,
			StopTimeFrom: param.NewOpt[string]("x"),
			StopTimeTo: param.NewOpt[string]("x"),
			PackageState: api17track.TrackInfoResponseV1DataAcceptedItemTrackE0,
			TrackingState: api17track.TrackListQueryV1TrackingState0,
			PageNo: param.NewOpt[int64](0),
		},
	)
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTrackingDelete(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := api17track.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Tracking.Delete(context.TODO(), []api17track.DeleteTrackItemV1{api17track.DeleteTrackItemV1{Number: "x", Carrier: 0}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTrackingChangeCarrier(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := api17track.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Tracking.ChangeCarrier(context.TODO(), []api17track.ChangeCarrierItemV1{api17track.ChangeCarrierItemV1{Number: "x", CarrierNew: 0}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTrackingChangeInfoWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := api17track.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Tracking.ChangeInfo(
		context.TODO(),
		api17track.TrackingChangeInfoParams{
			Number: "x",
			Carrier: param.NewOpt[int64](0),
			Items: api17track.ChangeInfoItemV1Items{Tag: "x", Param: "x"},
		},
	)
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTrackingGetInfo(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := api17track.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Tracking.GetInfo(context.TODO(), []api17track.TrackNumberRefV1{api17track.TrackNumberRefV1{Number: "x"}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTrackingPush(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := api17track.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Tracking.Push(context.TODO(), []api17track.TrackNumberRefV1{api17track.TrackNumberRefV1{Number: "x"}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTrackingRegister(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := api17track.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Tracking.Register(context.TODO(), []api17track.RegisterItemV1{api17track.RegisterItemV1{Number: "x"}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTrackingRetrack(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := api17track.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Tracking.Retrack(context.TODO(), []api17track.TrackNumberRefV1{api17track.TrackNumberRefV1{Number: "x"}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTrackingStop(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := api17track.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Tracking.Stop(context.TODO(), []api17track.TrackNumberRefV1{api17track.TrackNumberRefV1{Number: "x"}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
