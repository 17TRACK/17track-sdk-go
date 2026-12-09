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

func TestAirCargoListWithOptionalParams(t *testing.T) {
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
	_, err := client.AirCargo.List(
		context.TODO(),
		api17track.AirCargoListParams{
			Number: param.NewOpt[string]("x"),
			Icao: param.NewOpt[string]("x"),
			RegisterTimeFrom: param.NewOpt[string]("x"),
			RegisterTimeTo: param.NewOpt[string]("x"),
			TrackTimeFrom: param.NewOpt[string]("x"),
			TrackTimeTo: param.NewOpt[string]("x"),
			TrackingStatus: api17track.TrackListQueryTrackingStatusTracking,
			PushTimeFrom: param.NewOpt[string]("x"),
			PushTimeTo: param.NewOpt[string]("x"),
			PushStatus: api17track.TrackListQueryPushStatusNotPushed,
			StopTrackTimeFrom: param.NewOpt[string]("x"),
			StopTrackTimeTo: param.NewOpt[string]("x"),
			PackageStatus: api17track.AwbTrackListQueryPackageStatusNotFound,
			OrderBy: api17track.TrackListQueryOrderByRegisterTimeAsc,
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

func TestAirCargoDelete(t *testing.T) {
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
	_, err := client.AirCargo.Delete(context.TODO(), []api17track.AwbNumberRef{api17track.AwbNumberRef{Number: "x"}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAirCargoGetInfo(t *testing.T) {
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
	_, err := client.AirCargo.GetInfo(context.TODO(), []api17track.AwbNumberRef{api17track.AwbNumberRef{Number: "x"}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAirCargoPush(t *testing.T) {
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
	_, err := client.AirCargo.Push(context.TODO(), []api17track.AwbNumberRef{api17track.AwbNumberRef{Number: "x"}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAirCargoRegister(t *testing.T) {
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
	_, err := client.AirCargo.Register(context.TODO(), []api17track.AwbRegisterItem{api17track.AwbRegisterItem{Number: "x"}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAirCargoRetrack(t *testing.T) {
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
	_, err := client.AirCargo.Retrack(context.TODO(), []api17track.AwbNumberRef{api17track.AwbNumberRef{Number: "x"}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAirCargoStop(t *testing.T) {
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
	_, err := client.AirCargo.Stop(context.TODO(), []api17track.AwbNumberRef{api17track.AwbNumberRef{Number: "x"}})
	if err != nil {
		var apierr *requestconfig.APIError
		if errors.As(err, &apierr) {
			t.Log(apierr.Error())
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
