package octopusdeploy_framework

import (
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// feedAs returns feed as T, the feed type a resource manages. When the server returns another type, such as when
// importing the ID of a different kind of feed, it reports an error naming that type instead.
func feedAs[T feeds.IFeed](feed feeds.IFeed, diags *diag.Diagnostics) (T, bool) {
	typed, ok := feed.(T)
	if !ok {
		diags.AddError("Unexpected feed type", fmt.Sprintf("feed %s is a %s feed, which this resource does not manage", feed.GetID(), feed.GetFeedType()))
	}
	return typed, ok
}

// feedSpaceID returns the space the server reports for a feed, falling back to the given space ID when it reports
// none.
func feedSpaceID(feed feeds.IFeed, spaceID string) string {
	if feed.GetSpaceID() != "" {
		return feed.GetSpaceID()
	}
	return spaceID
}
