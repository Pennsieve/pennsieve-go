package pennsieve

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/pennsieve/pennsieve-go/pkg/pennsieve/models/ps_package"
	"net/http"
	"testing"

	"github.com/pennsieve/pennsieve-go/pkg/pennsieve/models/viewerassets"
	"github.com/stretchr/testify/suite"
)

type PackageServiceTestSuite struct {
	suite.Suite
	MockPennsieveServer
	MockCognitoServer
	TestService PackageService
	client      *Client
	// API2Server serves the calls that go to ApiHost2.
	API2Server MockPennsieveServer
}

func (s *PackageServiceTestSuite) SetupTest() {
	s.MockCognitoServer = NewMockCognitoServerDefault(s.T())
	s.MockPennsieveServer = NewMockPennsieveServerDefault(s.T())
	AWSEndpoints = AWSCognitoEndpoints{IdentityProviderEndpoint: s.IdProviderServer.URL}
	s.API2Server = NewMockPennsieveServerDefault(s.T())
	s.client = NewClient(APIParams{
		ApiHost:  s.Server.URL,
		ApiHost2: s.API2Server.Server.URL,
	})
	s.TestService = s.client.Package
}

func (s *PackageServiceTestSuite) TearDownTest() {
	s.MockPennsieveServer.Close()
	s.API2Server.Close()
	s.MockCognitoServer.Close()
	AWSEndpoints.Reset()
}

//TestGetPresignedUrl tests GET presigned url. This also invokes the GET Package Sources endpoint.
func (s *PackageServiceTestSuite) TestGetPresignedUrl() {
	expectedPackageId := "N:Package:1234"
	expectedName := "Test Package"
	expectedUrl := "https://1234"
	expectedFileId := 123
	expectedFileName := "File1.txt"

	expectedPath := fmt.Sprintf("/packages/%s/sources-paged", expectedPackageId)
	s.Mux.HandleFunc(expectedPath, func(writer http.ResponseWriter, request *http.Request) {
		s.Equalf("GET", request.Method, "expected method GET, got: %q", request.Method)
		packageResponse := ps_package.GetPackageSourcesResponse{
			Limit:  0,
			Offset: 0,
			Results: []ps_package.Result{
				{
					Content: ps_package.Content{
						PackageID: "1234",
						Name:      expectedName,
						Filename:  expectedFileName,
						S3Bucket:  "s3://testBucket",
						S3Key:     "s3://testBucket/testFile",
						ID:        int64(expectedFileId),
					},
				},
			},
			TotalCount: 0,
		}
		body, err := json.Marshal(packageResponse)
		if s.NoError(err) {
			_, err := writer.Write(body)
			s.NoError(err)
		}
	})

	expectedPath2 := fmt.Sprintf("/packages/%s/files/%d", expectedPackageId, expectedFileId)
	s.Mux.HandleFunc(expectedPath2, func(writer http.ResponseWriter, request *http.Request) {
		s.Equalf("GET", request.Method, "expected method GET, got: %q", request.Method)
		packageResponse := ps_package.GetPresignedUrlDTO{URL: expectedUrl}
		body, err := json.Marshal(packageResponse)
		if s.NoError(err) {
			_, err := writer.Write(body)
			s.NoError(err)
		}
	})

	getPackageResp, err := s.TestService.GetPresignedUrl(context.Background(), expectedPackageId, false)
	if s.NoError(err) {
		s.Equal(expectedFileName, getPackageResp.Files[0].Name, "unexpected name")
		s.Equal(expectedUrl, getPackageResp.Files[0].URL, "unexpected url")
	}
}

const viewerAssetsListBody = `{
  "assets": [
    {
      "id": "a1",
      "dataset_id": "N:dataset:1",
      "name": "EEG zarr",
      "asset_type": "timeseries-zarr",
      "asset_url": "https://cdn.example/viewer-assets/a1/",
      "properties": {"channels": 64, "rate": 256.5},
      "status": "ready",
      "package_ids": ["N:package:1", "N:package:2"],
      "chat_session_id": "chat-1",
      "created_at": "2026-12-01T10:20:30Z"
    },
    {
      "id": "a2",
      "dataset_id": "N:dataset:1",
      "name": "figure",
      "asset_type": "image",
      "properties": null,
      "status": "created",
      "package_ids": ["N:package:1"],
      "created_at": "2026-12-02T00:00:00Z"
    }
  ],
  "cloudfront": {
    "base_url": "https://cdn.example",
    "policy": "pol",
    "signature": "sig",
    "key_pair_id": "KID",
    "policy_info": {
      "resource_pattern": "https://cdn.example/viewer-assets/*",
      "expires_at": 1796120400,
      "expires_at_iso": "2026-12-01T11:20:00Z"
    }
  }
}`

// TestGetViewerAssets tests GET /packages/assets, including that both query
// parameters are escaped and every field decodes.
func (s *PackageServiceTestSuite) TestGetViewerAssets() {
	s.API2Server.Mux.HandleFunc("/packages/assets",
		func(w http.ResponseWriter, r *http.Request) {
			s.Equal("GET", r.Method)
			s.Equal("/packages/assets", r.URL.Path)
			s.Equal("N:dataset:1", r.URL.Query().Get("dataset_id"))
			s.Equal("N:package:1&x=2",
				r.URL.Query().Get("package_id"))
			s.Contains(r.URL.RawQuery,
				"dataset_id=N%3Adataset%3A1")
			s.Equal(
				fmt.Sprintf("Bearer %s",
					s.client.APISession.Token),
				r.Header.Get("Authorization"))
			_, err := w.Write([]byte(viewerAssetsListBody))
			s.NoError(err)
		})

	res, err := s.TestService.GetViewerAssets(context.Background(),
		"N:dataset:1", "N:package:1&x=2")
	if !s.NoError(err) {
		return
	}
	s.Require().Len(res.Assets, 2)

	a := res.Assets[0]
	s.Equal("a1", a.ID)
	s.Equal("N:dataset:1", a.DatasetID)
	s.Equal("EEG zarr", a.Name)
	s.Equal(viewerassets.AssetTypeTimeseriesZarr, a.AssetType)
	s.Equal("https://cdn.example/viewer-assets/a1/", a.AssetURL)
	s.JSONEq(`{"channels": 64, "rate": 256.5}`, string(a.Properties))
	s.Equal(viewerassets.StatusReady, a.Status)
	s.Equal([]string{"N:package:1", "N:package:2"}, a.PackageIDs)
	s.Equal("chat-1", a.ChatSessionID)
	s.Equal("2026-12-01T10:20:30Z", a.CreatedAt)

	b := res.Assets[1]
	s.Equal("image", b.AssetType)
	s.Empty(b.AssetURL)
	s.Equal("null", string(b.Properties))
	s.Empty(b.ChatSessionID)

	cf := res.CloudFront
	s.Require().NotNil(cf)
	s.Equal("https://cdn.example", cf.BaseURL)
	s.Equal("pol", cf.Policy)
	s.Equal("sig", cf.Signature)
	s.Equal("KID", cf.KeyPairID)
	s.Require().NotNil(cf.PolicyInfo)
	s.Equal("https://cdn.example/viewer-assets/*",
		cf.PolicyInfo.ResourcePattern)
	s.Equal(int64(1796120400), cf.PolicyInfo.ExpiresAt)
	s.Equal("2026-12-01T11:20:00Z", cf.PolicyInfo.ExpiresAtISO)
}

func (s *PackageServiceTestSuite) TestGetViewerAssetsMissingCloudFront() {
	s.API2Server.Mux.HandleFunc("/packages/assets",
		func(w http.ResponseWriter, r *http.Request) {
			_, err := w.Write([]byte(`{"assets": []}`))
			s.NoError(err)
		})

	res, err := s.TestService.GetViewerAssets(context.Background(),
		"N:dataset:1", "N:package:1")
	if s.NoError(err) {
		s.Empty(res.Assets)
		s.Nil(res.CloudFront)
	}
}

// An empty id must not reach the service, which would list the dataset
// assets that have no package link instead. The mock's "/" handler fails
// the test on any request.
func (s *PackageServiceTestSuite) TestGetViewerAssetsEmptyIds() {
	_, err := s.TestService.GetViewerAssets(context.Background(),
		"N:dataset:1", "")
	s.Error(err)
	_, err = s.TestService.GetViewerAssets(
		context.Background(), "", "N:package:1")
	s.Error(err)
}

func (s *PackageServiceTestSuite) TestGetViewerAssetsBadRequest() {
	s.API2Server.Mux.HandleFunc("/packages/assets",
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write(
				[]byte(`{"message":` +
					`"failed to resolve package"}`))
		})

	_, err := s.TestService.GetViewerAssets(context.Background(),
		"N:dataset:1", "N:package:missing")
	var httpErr *HTTPError
	if s.ErrorAs(err, &httpErr) {
		s.Equal(http.StatusBadRequest, httpErr.StatusCode)
	}
}

// An empty id must fail locally. An empty assetId would otherwise hit the
// list route. The mock's "/" handler fails the test on any request.
func (s *PackageServiceTestSuite) TestGetViewerAssetEmptyIds() {
	_, err := s.TestService.GetViewerAsset(context.Background(),
		"N:dataset:1", "")
	s.Error(err)
	_, err = s.TestService.GetViewerAsset(context.Background(), "", "a1")
	s.Error(err)
}

// TestGetViewerAsset tests GET /packages/assets/{id}.
func (s *PackageServiceTestSuite) TestGetViewerAsset() {
	s.API2Server.Mux.HandleFunc("/packages/assets/",
		func(w http.ResponseWriter, r *http.Request) {
			s.Equal("GET", r.Method)
			s.Equal("N:dataset:1", r.URL.Query().Get("dataset_id"))
			s.Equal(
				fmt.Sprintf("Bearer %s",
					s.client.APISession.Token),
				r.Header.Get("Authorization"))
			switch r.URL.Path {
			case "/packages/assets/a1":
				_, err := w.Write([]byte(`{
  "asset": {
    "id": "a1", "dataset_id": "N:dataset:1", "name": "EEG zarr",
    "asset_type": "timeseries-zarr", "properties": {"k": "v"},
    "status": "ready", "package_ids": ["N:package:1"],
    "created_at": "2026-12-01T10:20:30Z"
  },
  "cloudfront": {
    "base_url": "https://cdn.example", "policy": "pol",
    "signature": "sig", "key_pair_id": "KID",
    "policy_info": {"resource_pattern": "https://cdn.example/*",
      "expires_at": 1796120400, "expires_at_iso": "2026-12-01T11:20:00Z"}
  }
}`))
				s.NoError(err)
			case "/packages/assets/a2":
				_, err := w.Write(
					[]byte(`{"asset": {"id": "a2"}}`))
				s.NoError(err)
			default:
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write(
					[]byte(`{"message":"asset not found"}`))
			}
		})

	res, err := s.TestService.GetViewerAsset(context.Background(),
		"N:dataset:1", "a1")
	if s.NoError(err) {
		s.Equal("a1", res.Asset.ID)
		s.Equal("EEG zarr", res.Asset.Name)
		s.Equal(viewerassets.AssetTypeTimeseriesZarr,
			res.Asset.AssetType)
		s.JSONEq(`{"k": "v"}`, string(res.Asset.Properties))
		s.Equal(viewerassets.StatusReady, res.Asset.Status)
		s.Equal([]string{"N:package:1"}, res.Asset.PackageIDs)
		s.Equal("2026-12-01T10:20:30Z", res.Asset.CreatedAt)
		s.Require().NotNil(res.CloudFront)
		s.Equal("KID", res.CloudFront.KeyPairID)
		s.Require().NotNil(res.CloudFront.PolicyInfo)
		s.Equal(int64(1796120400), res.CloudFront.PolicyInfo.ExpiresAt)
	}

	res, err = s.TestService.GetViewerAsset(context.Background(),
		"N:dataset:1", "a2")
	if s.NoError(err) {
		s.Nil(res.CloudFront)
	}

	_, err = s.TestService.GetViewerAsset(context.Background(),
		"N:dataset:1", "missing")
	var httpErr *HTTPError
	if s.ErrorAs(err, &httpErr) {
		s.Equal(http.StatusNotFound, httpErr.StatusCode)
	}
}

// An id with path characters stays one path segment.
func (s *PackageServiceTestSuite) TestGetViewerAssetEscapesId() {
	var gotPath string
	s.API2Server.Mux.HandleFunc("/packages/assets/",
		func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.EscapedPath()
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"asset not found"}`))
		})

	_, err := s.TestService.GetViewerAsset(context.Background(),
		"N:dataset:1", "../x")
	var httpErr *HTTPError
	s.ErrorAs(err, &httpErr, "the id stays one path segment")
	s.Equal("/packages/assets/..%2Fx", gotPath)
}

func TestPackageServiceSuite(t *testing.T) {
	suite.Run(t, new(PackageServiceTestSuite))
}
