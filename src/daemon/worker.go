package daemon

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path"

	"github.com/golang/glog"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/alerting"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/cache"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/flags"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/next"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/sourcemap"
)

func combineErrors(initialError error, errs ...error) error {
	for _, err := range errs {
		if err != nil {
			if initialError == nil {
				initialError = err
			} else {
				initialError = fmt.Errorf("%v; %w", initialError, err)
			}
		}
	}

	return initialError
}

// DoWork is the function that is intended to perform the main work of the daemon.
// It takes a context.Context parameter, which can be used to manage cancellation and timeouts for the work being performed.
// It is exported to allow single run work.
func DoWork() (workErr error) {
	defer func() {
		if err := cache.Prune(); err != nil {
			workErr = combineErrors(workErr, fmt.Errorf("pruning cache: %w", err))
		}
	}()

	buildManifest, nextData, initialAssetUrls, err := next.FetchInitialNextPageData()
	if err != nil {
		if errors.Is(err, next.CachedBuildIdIsSameError) {
			return err
		}

		return err
	}

	uri, err := url.Parse(*flags.Url)
	if err != nil {
		return err
	}

	glog.Infof("Got new build ID: %s, proceeding to fetch all site assets and source maps.", nextData.BuildId)
	alerting.Alert(
		context.Background(),
		fmt.Sprintf("Build ID Update (%s)", path.Join(uri.Host, uri.Path)),
		fmt.Sprintf("New build ID detected for site %s: %s. Proceeding to fetch all site assets and source maps.", path.Join(uri.Host, uri.Path), nextData.BuildId),
	)

	assets, errs := next.FetchAndResolveAllSiteAssets(nextData.AssetPrefix, initialAssetUrls, buildManifest)
	if len(errs) > 0 {
		return combineErrors(errors.New("error resolving all site assets"), errs...)
	}

	sourceMaps, errs := sourcemap.FetchAndWriteAllSourceMaps(nextData.AssetPrefix, assets)
	if len(errs) > 0 {
		return combineErrors(errors.New("error writing all source maps"), errs...)
	}

	// Calculate the ratio of assets to source maps
	assetCount := len(assets)
	sourceMapCount := len(sourceMaps)
	ratio := float64(sourceMapCount) / float64(assetCount)

	glog.Infof("Successfully fetched and wrote all site assets and source maps. %d/%d, Ratio: %.2f%%", sourceMapCount, assetCount, ratio*100)

	return nil
}
