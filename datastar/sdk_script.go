package datastar

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-datastar/static"
	"github.com/larsartmann/templ-components/utils"
)

// ErrSelfHostVersionMismatch reports an SDKScript that asks for the pinned
// bundle inline (Src SelfHost) together with a Version the bundle is not.
var ErrSelfHostVersionMismatch = errors.New(
	"SDKScript with Src SelfHost cannot serve another Version than the pinned bundle",
)

// SelfHost is the sentinel value for SDKScriptProps.Src that renders the
// pinned runtime bundle inline instead of loading it from a URL: the bytes of
// github.com/larsartmann/go-datastar/static, the build the default CDN URL
// names, in a <script type="module">. No CDN host is needed in script-src and
// no request leaves the page. It is the counterpart of layout.HTMXSelfHost.
//
//	@datastar.SDKScript(datastar.SDKScriptProps{Src: datastar.SelfHost, Nonce: nonce})
//
// Version must be empty or the pinned version ([DatastarVersion1_0_4]): the
// inline bytes cannot be any other build, and rendering fails rather than
// serving a runtime the consumer did not ask for.
const SelfHost = "self"

// SDKScriptProps configures injection of the Datastar runtime <script> tag.
// Include this once per page in your layout, alongside or instead of the HTMX
// script. Datastar loads as an ES module (deferred by default).
//
//	@datastar.SDKScript(datastar.DefaultSDKScriptProps())
//
// Pinned bundle inline, no CDN:
//
//	@datastar.SDKScript(datastar.SDKScriptProps{Src: datastar.SelfHost})
type SDKScriptProps struct {
	utils.BaseProps

	// Version pins the Datastar runtime version. Defaults to DatastarVersion1_0_4.
	// Set to "" to use the default. With Src SelfHost only the pinned version is
	// accepted: the inline bundle is that build.
	Version DatastarVersion

	// CDN overrides the CDN base URL. Defaults to the jsDelivr GitHub CDN.
	// Consumers can point this at their own origin or pnpm mirror.
	CDN string

	// Src overrides the full script URL — use for self-hosting a copy you
	// serve yourself. When set, Version and CDN are ignored. The sentinel
	// SelfHost renders the pinned bundle inline instead of loading a URL.
	Src string
}

// DefaultSDKScriptProps returns sensible defaults for the Datastar runtime script.
func DefaultSDKScriptProps() SDKScriptProps {
	return SDKScriptProps{ //nolint:exhaustruct_v5 // intentionally minimal defaults
		Version: defaultDatastarVersion,
	}
}

// scriptSrc resolves the final src URL for the Datastar runtime script.
// When Src is set, it takes precedence (self-hosting). Otherwise the CDN
// URL is built from Version and CDN.
func scriptSrc(props SDKScriptProps) string {
	if props.Src != "" {
		return props.Src
	}

	return datastarScriptURL(props.Version, props.CDN)
}

// selfHostScriptComponent renders the pinned runtime bundle inline through the
// canonical module-script writer, so the nonce follows the omit-empty rule and
// the ADR-0047 precedence. Version must be empty or the pinned version: the
// inline bytes cannot be any other build, and a silent mismatch would run a
// runtime the consumer did not ask for.
func selfHostScriptComponent(props SDKScriptProps) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if props.Version != "" && props.Version != defaultDatastarVersion {
			return fmt.Errorf(
				"%w: Version %q requested, bundle is %s — clear Version or set it to the pinned version",
				ErrSelfHostVersionMismatch,
				props.Version,
				defaultDatastarVersion,
			)
		}

		return utils.ModuleScriptComponent(props.Nonce, string(static.Bytes()), "datastar self-hosted runtime").
			Render(ctx, w)
	})
}
