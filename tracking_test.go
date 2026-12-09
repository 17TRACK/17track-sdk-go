package api17track_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/17track/17track-sdk-go/v2"
	"github.com/17track/17track-sdk-go/v2/internal/requestconfig"
	"github.com/17track/17track-sdk-go/v2/internal/testutil"
	"github.com/17track/17track-sdk-go/v2/option"
	"github.com/17track/17track-sdk-go/v2/packages/param"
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
			DataOrigin: api17track.TrackListQueryDataOriginAPI,
			PackageStatus: api17track.LatestStatusStatusNotFound,
			RegisterTimeFrom: param.NewOpt[string]("x"),
			RegisterTimeTo: param.NewOpt[string]("x"),
			TrackingStatus: api17track.TrackListQueryTrackingStatusTracking,
			SyncStatus: param.NewOpt[bool](true),
			TrackTimeFrom: param.NewOpt[string]("x"),
			TrackTimeTo: param.NewOpt[string]("x"),
			PushTimeFrom: param.NewOpt[string]("x"),
			PushTimeTo: param.NewOpt[string]("x"),
			PushStatus: api17track.TrackListQueryPushStatusNotPushed,
			PushStatusCode: param.NewOpt[int64](0),
			StopTrackTimeFrom: param.NewOpt[string]("x"),
			StopTrackTimeTo: param.NewOpt[string]("x"),
			PageNo: param.NewOpt[int64](0),
			OrderBy: api17track.TrackListQueryOrderByRegisterTimeAsc,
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
	_, err := client.Tracking.Delete(context.TODO(), []api17track.TrackNumberRef{api17track.TrackNumberRef{Number: "x"}})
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
	_, err := client.Tracking.ChangeCarrier(context.TODO(), []api17track.ChangeCarrierItem{api17track.ChangeCarrierItem{Number: "x", CarrierNew: 0}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTrackingChangeInfo(t *testing.T) {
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
	_, err := client.Tracking.ChangeInfo(context.TODO(), []api17track.ChangeInfoItem{api17track.ChangeInfoItem{Number: "x", Items: api17track.ChangeInfoFields{}}})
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
	_, err := client.Tracking.GetInfo(context.TODO(), []api17track.TrackNumberRef{api17track.TrackNumberRef{Number: "x"}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestTrackingGetRealTimeInfo(t *testing.T) {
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
	_, err := client.Tracking.GetRealTimeInfo(context.TODO(), []api17track.RealTimeTrackItem{api17track.RealTimeTrackItem{Number: "x"}})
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
	_, err := client.Tracking.Push(context.TODO(), []api17track.TrackNumberRef{api17track.TrackNumberRef{Number: "x"}})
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
	_, err := client.Tracking.Register(context.TODO(), []api17track.RegisterItem{api17track.RegisterItem{Number: "x"}})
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
	_, err := client.Tracking.Retrack(context.TODO(), []api17track.TrackNumberRef{api17track.TrackNumberRef{Number: "x"}})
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
	_, err := client.Tracking.Stop(context.TODO(), []api17track.TrackNumberRef{api17track.TrackNumberRef{Number: "x"}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
