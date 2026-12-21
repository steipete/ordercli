package cli

import (
	"github.com/steipete/ordercli/internal/browserauth"
	"github.com/steipete/ordercli/internal/browserhistory"
	"github.com/steipete/ordercli/internal/chromecookies"
	"github.com/steipete/ordercli/internal/deliveroo"
)

var (
	chromeLoadCookieHeader          = chromecookies.LoadCookieHeader
	browserOAuthTokenPassword       = browserauth.OAuthTokenPassword
	deliverooResolveLatestStatusURL = browserhistory.ResolveLatestDeliverooStatusURL
	deliverooFetchPublicStatus      = deliveroo.FetchPublicStatus
)
