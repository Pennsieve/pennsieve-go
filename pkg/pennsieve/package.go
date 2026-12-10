package pennsieve

import (
	"context"
	"fmt"
	"github.com/pennsieve/pennsieve-go/pkg/pennsieve/models/download"
	"github.com/pennsieve/pennsieve-go/pkg/pennsieve/models/ps_package"
	"log"
	"net/http"
)

type PackageService interface {
	GetPresignedUrl(ctx context.Context, packageId string, short bool) (*ps_package.GetPresignedUrlResponse, error)
	GetPackageSources(ctx context.Context, packageId string) (*ps_package.GetPackageSourcesResponse, error)
	SetBaseUrl(url string, url2 string)
}

type packageService struct {
	client   PennsieveHTTPClient
	baseUrl  string
	baseUrl2 string
}

func NewPackageService(client PennsieveHTTPClient, baseUrl string, baseUrl2 string) *packageService {
	return &packageService{
		client:   client,
		baseUrl:  baseUrl,
		baseUrl2: baseUrl2,
	}

}

func (p *packageService) SetBaseUrl(url string, url2 string) {
	p.baseUrl = url
	p.baseUrl2 = url2
}

// GetPackageSources returns an array of package resource files.
func (p *packageService) GetPackageSources(ctx context.Context, packageId string) (*ps_package.GetPackageSourcesResponse, error) {

	req, err := http.NewRequest("GET", fmt.Sprintf("%s/packages/%s/sources-paged", p.baseUrl, packageId), nil)
	if err != nil {
		return nil, err
	}

	if ctx == nil {
		ctx = req.Context()
	}

	fmt.Println(req.URL.String())
	res := ps_package.GetPackageSourcesResponse{}
	if err := p.client.sendRequest(ctx, req, &res); err != nil {
		log.Println("Error getting sources for package:", err)
		return nil, err
	}

	return &res, nil
}

// GetPresignedUrl returns pre-signed URLs for the files of a package. The
// links come from download-service, which counts them against the user's
// and workspace's download limits; short is ignored.
func (p *packageService) GetPresignedUrl(ctx context.Context, packageId string, short bool) (*ps_package.GetPresignedUrlResponse, error) {

	// --- Get the package's dataset ---
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/packages/%s", p.baseUrl, packageId), nil)
	if err != nil {
		return nil, err
	}
	if ctx == nil {
		ctx = req.Context()
	}
	pkg := ps_package.GetPackageResponse{}
	if err := p.client.sendRequest(ctx, req, &pkg); err != nil {
		log.Println("Error getting presigned url for package:", err)
		return nil, err
	}
	if pkg.Content.DatasetNodeId == "" {
		return nil, fmt.Errorf("package %s has no dataset", packageId)
	}

	// --- Get Presigned URLs from download-service ---
	var resultFileInfo []ps_package.PresignedFileInfo
	downloads := NewDownloadService(p.client, p.baseUrl2)
	manifestReq := download.ManifestRequest{NodeIds: []string{packageId}}
	err = downloads.WalkManifest(ctx, pkg.Content.DatasetNodeId, manifestReq, func(page *download.ManifestPage) error {
		for _, f := range page.Data {
			resultFileInfo = append(resultFileInfo, ps_package.PresignedFileInfo{URL: f.URL, Name: f.FileName})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &ps_package.GetPresignedUrlResponse{
		Files: resultFileInfo,
	}, nil

}
