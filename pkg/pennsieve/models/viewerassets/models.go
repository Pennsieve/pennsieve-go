// Package viewerassets holds the models for the packages-service viewer
// asset endpoints (GET /packages/assets and GET /packages/assets/{id}).
package viewerassets

import "encoding/json"

// Wire values the service uses. They are here so callers do not repeat the
// strings; choosing which asset to use stays with the caller.
const (
	// AssetTypeTimeseriesZarr is the asset_type of a timeseries zarr.
	AssetTypeTimeseriesZarr = "timeseries-zarr"
	// StatusCreated is the status of an asset that is still being uploaded.
	StatusCreated = "created"
	// StatusReady is the status of an asset whose upload has finished.
	StatusReady = "ready"
)

// ViewerAsset is a viewer asset attached to a dataset and, optionally, to
// one or more of its packages.
type ViewerAsset struct {
	ID        string `json:"id"`
	DatasetID string `json:"dataset_id"`
	Name      string `json:"name"`
	AssetType string `json:"asset_type"`
	// AssetURL is empty when the service has no URL for the asset.
	AssetURL string `json:"asset_url,omitempty"`
	// Properties is free-form JSON, or null when the asset has none.
	Properties json.RawMessage `json:"properties"`
	Status     string          `json:"status"`
	PackageIDs []string        `json:"package_ids"`
	// ChatSessionID is set only while the asset is a chat-scoped figure.
	ChatSessionID string `json:"chat_session_id,omitempty"`
	// CreatedAt is an RFC3339 timestamp at second precision. It stays a
	// string so callers can compare it exactly as the service sent it.
	CreatedAt string `json:"created_at"`
}

// CloudFrontSigning holds the signed-URL components for reading assets
// through CloudFront. The service omits it when signing is unavailable.
type CloudFrontSigning struct {
	BaseURL    string      `json:"base_url"`
	Policy     string      `json:"policy"`
	Signature  string      `json:"signature"`
	KeyPairID  string      `json:"key_pair_id"`
	PolicyInfo *PolicyInfo `json:"policy_info,omitempty"`
}

// PolicyInfo describes the CloudFront policy behind a signature.
type PolicyInfo struct {
	ResourcePattern string `json:"resource_pattern"`
	// ExpiresAt is the expiry in epoch seconds.
	ExpiresAt    int64  `json:"expires_at"`
	ExpiresAtISO string `json:"expires_at_iso"`
}

// ListViewerAssetsResponse is the body of GET /packages/assets.
type ListViewerAssetsResponse struct {
	Assets []ViewerAsset `json:"assets"`
	// CloudFront is nil when the service returned no signing block.
	CloudFront *CloudFrontSigning `json:"cloudfront,omitempty"`
}

// GetViewerAssetResponse is the body of GET /packages/assets/{id}.
type GetViewerAssetResponse struct {
	Asset ViewerAsset `json:"asset"`
	// CloudFront is nil when the service returned no signing block.
	CloudFront *CloudFrontSigning `json:"cloudfront,omitempty"`
}
