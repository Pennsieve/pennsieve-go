package pennsieve

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/pennsieve/pennsieve-go/pkg/pennsieve/models/download"
	"github.com/pennsieve/pennsieve-go/pkg/pennsieve/models/ps_package"
	"net/http"
	"testing"

	"github.com/stretchr/testify/suite"
)

type PackageServiceTestSuite struct {
	suite.Suite
	MockPennsieveServer
	MockCognitoServer
	TestService PackageService
}

func (s *PackageServiceTestSuite) SetupTest() {
	s.MockCognitoServer = NewMockCognitoServerDefault(s.T())
	s.MockPennsieveServer = NewMockPennsieveServerDefault(s.T())
	AWSEndpoints = AWSCognitoEndpoints{IdentityProviderEndpoint: s.IdProviderServer.URL}
	client := NewClient(APIParams{
		ApiHost:  s.Server.URL,
		ApiHost2: s.Server.URL,
	})
	s.TestService = client.Package
}

func (s *PackageServiceTestSuite) TearDownTest() {
	s.MockPennsieveServer.Close()
	s.MockCognitoServer.Close()
	AWSEndpoints.Reset()
}

// TestGetPresignedUrl tests that a package's links come from download-service,
// for the package's dataset, page by page.
func (s *PackageServiceTestSuite) TestGetPresignedUrl() {
	expectedPackageId := "N:Package:1234"
	expectedDatasetId := "N:dataset:5678"

	s.Mux.HandleFunc(fmt.Sprintf("/packages/%s", expectedPackageId), func(writer http.ResponseWriter, request *http.Request) {
		s.Equalf("GET", request.Method, "expected method GET, got: %q", request.Method)
		_, err := writer.Write([]byte(fmt.Sprintf(`{"content":{"id":%q,"datasetNodeId":%q}}`, expectedPackageId, expectedDatasetId)))
		s.NoError(err)
	})

	pages := 0
	s.Mux.HandleFunc("/downloads/manifests", func(writer http.ResponseWriter, request *http.Request) {
		s.Equalf("POST", request.Method, "expected method POST, got: %q", request.Method)
		s.Equal(expectedDatasetId, request.URL.Query().Get("dataset_id"))
		var body download.ManifestRequest
		s.NoError(json.NewDecoder(request.Body).Decode(&body))
		s.Equal([]string{expectedPackageId}, body.NodeIds)

		page := download.ManifestPage{
			Data: []download.ManifestFile{{FileName: "File1.txt", URL: "https://1"}},
			Next: "page2",
		}
		if body.Cursor == "page2" {
			page = download.ManifestPage{Data: []download.ManifestFile{{FileName: "File2.txt", URL: "https://2"}}}
		}
		pages++
		s.NoError(json.NewEncoder(writer).Encode(page))
	})

	getPackageResp, err := s.TestService.GetPresignedUrl(context.Background(), expectedPackageId, false)
	if s.NoError(err) {
		s.Equal(2, pages)
		s.Equal([]ps_package.PresignedFileInfo{
			{URL: "https://1", Name: "File1.txt"},
			{URL: "https://2", Name: "File2.txt"},
		}, getPackageResp.Files)
	}
}

func TestPackageServiceSuite(t *testing.T) {
	suite.Run(t, new(PackageServiceTestSuite))
}
